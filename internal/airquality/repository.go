package airquality

import (
	"context"
	"fmt"
	"math"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entdevice "go-aiq-backend/internal/platform/ent/device"
	entreading "go-aiq-backend/internal/platform/ent/devicereading"
	entlocation "go-aiq-backend/internal/platform/ent/locationlog"
	"go-aiq-backend/internal/platform/ent/predicate"
	"go-aiq-backend/internal/platform/owner"
)

type Scope struct {
	OwnerID string
	Public  bool
}

// BucketPoint is one aggregated time bucket returned by BucketedAverages.
type BucketPoint struct {
	Bucket  time.Time
	Metrics AirQuality
}

type PublicMapReading struct {
	ID          uuid.UUID
	Name        string
	IsOutdoor   bool
	AQI         int
	PM25        float64
	Temperature float64
	Lat         float64
	Lon         float64
	MeasuredAt  time.Time
}

// Repository defines the data access interface for aggregated air quality
// data. On every method, a non-nil deviceID restricts the readings to that
// device (by internal id); nil aggregates across every device in scope (the
// owner's devices, or public ones).
type Repository interface {
	// AverageSince averages all metrics over readings created at or after
	// since, returning the sample count (0 when there is no data).
	AverageSince(ctx context.Context, since time.Time, deviceID *uuid.UUID, scope Scope) (*AirQuality, int, error)
	// BucketedAverages groups readings in [start, end) into date_trunc buckets
	// ("hour", "day" or "month") and averages each metric. Only buckets that
	// contain data are returned, ordered chronologically.
	BucketedAverages(ctx context.Context, start, end time.Time, bucket string, deviceID *uuid.UUID, scope Scope) ([]BucketPoint, error)
	// LatestLocation returns the location log entry with the newest taken_at,
	// or nil if none exists.
	LatestLocation(ctx context.Context, deviceID *uuid.UUID, scope Scope) (*Location, error)
	// LastSeen returns the timestamp of the most recent reading, or nil if no
	// readings exist at all.
	LastSeen(ctx context.Context, deviceID *uuid.UUID, scope Scope) (*time.Time, error)
	DeviceAccessible(ctx context.Context, deviceID uuid.UUID, scope Scope) (bool, error)
	LatestPublicMapReadings(ctx context.Context) ([]PublicMapReading, error)
}

// entRepository is an Ent-backed implementation of Repository over device readings.
type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates an air quality repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

// avgColumns selects avg() of every metric column under its own column name,
// so rows scan into avgRow via its `sql` tags.
func avgColumns() []string {
	return []string{
		entsql.As("avg(pm1_0)", "pm1_0"),
		entsql.As("avg(pm2_5)", "pm2_5"),
		entsql.As("avg(pm10_0)", "pm10_0"),
		entsql.As("avg(aqi)", "aqi"),
		entsql.As("avg(temperature)", "temperature"),
		entsql.As("avg(humidity)", "humidity"),
		entsql.As("avg(heat_index)", "heat_index"),
	}
}

// avgRow receives avg() aggregates. Metric pointers because avg() over zero
// rows is NULL. SampleCount and Bucket are only populated by the queries that
// select those columns (the scanner maps selected columns to fields by tag).
type avgRow struct {
	PM10        *float64  `sql:"pm1_0"`
	PM25        *float64  `sql:"pm2_5"`
	PM100       *float64  `sql:"pm10_0"`
	AQI         *float64  `sql:"aqi"`
	Temperature *float64  `sql:"temperature"`
	Humidity    *float64  `sql:"humidity"`
	HeatIndex   *float64  `sql:"heat_index"`
	SampleCount int       `sql:"sample_count"`
	Bucket      time.Time `sql:"bucket"`
}

// metrics converts a scanned row to AirQuality, rounding the averaged AQI.
func (r avgRow) metrics() AirQuality {
	deref := func(f *float64) float64 {
		if f == nil {
			return 0
		}
		return *f
	}
	return AirQuality{
		PM10:        deref(r.PM10),
		PM25:        deref(r.PM25),
		PM100:       deref(r.PM100),
		AQI:         int(math.Round(deref(r.AQI))),
		Temperature: deref(r.Temperature),
		Humidity:    deref(r.Humidity),
		HeatIndex:   deref(r.HeatIndex),
	}
}

// scopedQuery starts a reading query, optionally restricted to one device.
func (r *entRepository) scopedQuery(deviceID *uuid.UUID, scope Scope) *ent.DeviceReadingQuery {
	q := r.client.DeviceReading.Query()
	if deviceID != nil {
		q = q.Where(entreading.DeviceIDEQ(*deviceID))
	}
	if scope.Public {
		q = q.Where(entreading.HasDeviceWith(entdevice.IsPublic(true)))
	} else {
		q = q.Where(entreading.HasDeviceWith(entdevice.OwnerID(scope.OwnerID)))
	}
	return q
}

func (r *entRepository) DeviceAccessible(ctx context.Context, id uuid.UUID, scope Scope) (bool, error) {
	p := owner.Device(scope.OwnerID, id)
	if scope.Public {
		p = entdevice.And(entdevice.ID(id), entdevice.IsPublic(true))
	}
	return r.client.Device.Query().Where(p).Exist(ctx)
}

func (r *entRepository) AverageSince(ctx context.Context, since time.Time, deviceID *uuid.UUID, scope Scope) (*AirQuality, int, error) {
	var rows []avgRow

	err := r.scopedQuery(deviceID, scope).
		Where(entreading.CreatedAtGTE(since)).
		Modify(func(s *entsql.Selector) {
			s.Select(append(avgColumns(), entsql.As("count(*)", "sample_count"))...)
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, 0, fmt.Errorf("average since %s: %w", since, err)
	}
	if len(rows) == 0 || rows[0].SampleCount == 0 {
		return nil, 0, nil
	}

	m := rows[0].metrics()
	return &m, rows[0].SampleCount, nil
}

func (r *entRepository) BucketedAverages(ctx context.Context, start, end time.Time, bucket string, deviceID *uuid.UUID, scope Scope) ([]BucketPoint, error) {
	// bucket is one of the fixed date_trunc precisions used by the service,
	// never user input.
	switch bucket {
	case "hour", "day", "month":
	default:
		return nil, fmt.Errorf("invalid bucket %q", bucket)
	}

	var rows []avgRow

	err := r.scopedQuery(deviceID, scope).
		Where(
			entreading.CreatedAtGTE(start),
			entreading.CreatedAtLT(end),
		).
		Modify(func(s *entsql.Selector) {
			trunc := fmt.Sprintf("date_trunc('%s', created_at)", bucket)
			s.Select(append(avgColumns(), entsql.As(trunc, "bucket"))...).
				GroupBy("bucket").
				OrderBy("bucket")
		}).
		Scan(ctx, &rows)
	if err != nil {
		return nil, fmt.Errorf("bucketed averages by %s: %w", bucket, err)
	}

	points := make([]BucketPoint, 0, len(rows))
	for _, row := range rows {
		points = append(points, BucketPoint{Bucket: row.Bucket, Metrics: row.metrics()})
	}
	return points, nil
}

func (r *entRepository) LastSeen(ctx context.Context, deviceID *uuid.UUID, scope Scope) (*time.Time, error) {
	reading, err := r.scopedQuery(deviceID, scope).
		Order(entreading.ByCreatedAt(entsql.OrderDesc())).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("last seen: %w", err)
	}
	return &reading.CreatedAt, nil
}

func (r *entRepository) LatestLocation(ctx context.Context, deviceID *uuid.UUID, scope Scope) (*Location, error) {
	query := r.client.LocationLog.Query()
	if deviceID != nil {
		query = query.Where(entlocation.DeviceID(*deviceID))
	}
	if scope.Public {
		query = query.Where(entlocation.HasDeviceWith(entdevice.IsPublic(true), entdevice.IsLocationPublic(true)))
	} else {
		query = query.Where(entlocation.HasDeviceWith(entdevice.OwnerID(scope.OwnerID)))
	}
	location, err := query.
		Order(entlocation.ByTakenAt(entsql.OrderDesc())).
		First(ctx)
	if err != nil {
		if ent.IsNotFound(err) {
			return nil, nil
		}
		return nil, fmt.Errorf("latest location: %w", err)
	}

	return &Location{
		Lat:       location.Lat,
		Lon:       location.Lon,
		Provider:  string(location.Source),
		Timestamp: location.TakenAt,
	}, nil
}

// newestReadingPerDevice keeps a reading only when its device has no newer
// one (ties on created_at go to the higher id). The inner table needs its
// own alias: unaliased, both sides render as device_readings.<column>, the
// subquery compares each row with itself, and every reading is kept.
func newestReadingPerDevice(latest *entsql.Selector) {
	newer := entsql.Table(entreading.Table).As("newer")
	latest.Where(entsql.Not(entsql.Exists(
		entsql.Select().From(newer).Where(entsql.And(
			entsql.ColumnsEQ(newer.C(entreading.FieldDeviceID), latest.C(entreading.FieldDeviceID)),
			entsql.Or(
				entsql.ColumnsGT(newer.C(entreading.FieldCreatedAt), latest.C(entreading.FieldCreatedAt)),
				entsql.And(
					entsql.ColumnsEQ(newer.C(entreading.FieldCreatedAt), latest.C(entreading.FieldCreatedAt)),
					entsql.ColumnsGT(newer.C(entreading.FieldID), latest.C(entreading.FieldID)),
				),
			),
		)),
	)))
}

// currentLocationPerDevice keeps a location only when its device has none
// taken later. taken_at is unique per device, so there are no ties.
func currentLocationPerDevice(current *entsql.Selector) {
	newer := entsql.Table(entlocation.Table).As("newer")
	current.Where(entsql.Not(entsql.Exists(
		entsql.Select().From(newer).Where(entsql.And(
			entsql.ColumnsEQ(newer.C(entlocation.FieldDeviceID), current.C(entlocation.FieldDeviceID)),
			entsql.ColumnsGT(newer.C(entlocation.FieldTakenAt), current.C(entlocation.FieldTakenAt)),
		)),
	)))
}

func (r *entRepository) LatestPublicMapReadings(ctx context.Context) ([]PublicMapReading, error) {
	readings, err := r.client.DeviceReading.Query().
		Where(entreading.HasDeviceWith(entdevice.IsPublic(true), entdevice.IsLocationPublic(true))).
		Where(predicate.DeviceReading(newestReadingPerDevice)).
		WithDevice().
		Order(entreading.ByCreatedAt(entsql.OrderDesc())).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query map devices: %w", err)
	}

	locations, err := r.client.LocationLog.Query().
		Where(entlocation.HasDeviceWith(entdevice.IsPublic(true), entdevice.IsLocationPublic(true))).
		Where(predicate.LocationLog(currentLocationPerDevice)).
		All(ctx)
	if err != nil {
		return nil, fmt.Errorf("query map locations: %w", err)
	}
	current := make(map[uuid.UUID]*ent.LocationLog, len(locations))
	for _, location := range locations {
		current[location.DeviceID] = location
	}

	result := make([]PublicMapReading, 0, len(readings))
	for _, reading := range readings {
		location, ok := current[reading.DeviceID]
		if !ok {
			continue
		}
		d := reading.Edges.Device
		result = append(result, PublicMapReading{
			ID: d.ID, Name: d.Name, IsOutdoor: d.IsOutdoor,
			AQI: reading.Aqi, PM25: reading.Pm25, Temperature: reading.Temperature,
			Lat: location.Lat, Lon: location.Lon, MeasuredAt: reading.CreatedAt,
		})
	}
	return result, nil
}
