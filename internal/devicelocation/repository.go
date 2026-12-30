package devicelocation

import (
	"context"
	"time"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entlocation "go-aiq-backend/internal/platform/ent/locationlog"
	"go-aiq-backend/internal/platform/owner"
)

// Who sent an entry.
const (
	SourceMonitor = string(entlocation.SourceMonitor)
	SourceApp     = string(entlocation.SourceApp)
)

// NewLocation is a validated entry ready to store.
type NewLocation struct {
	Lat     float64
	Lon     float64
	Address *string
	Source  string
	TakenAt time.Time
}

// Repository defines data access for location logs.
type Repository interface {
	// Create stores an entry. If the device already has one with the same
	// TakenAt, it returns that one unchanged.
	Create(ctx context.Context, deviceID uuid.UUID, location NewLocation) (*Location, error)
	// DeviceOwned reports whether ownerID owns the device.
	DeviceOwned(ctx context.Context, ownerID string, deviceID uuid.UUID) (bool, error)
	// List returns up to limit entries, newest TakenAt first.
	List(ctx context.Context, deviceID uuid.UUID, limit int) ([]Location, error)
}

type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates a location log repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) Create(ctx context.Context, deviceID uuid.UUID, location NewLocation) (*Location, error) {
	row, err := r.client.LocationLog.Create().
		SetDeviceID(deviceID).
		SetLat(location.Lat).
		SetLon(location.Lon).
		SetNillableAddress(location.Address).
		SetSource(entlocation.Source(location.Source)).
		SetTakenAt(location.TakenAt).
		Save(ctx)
	if ent.IsConstraintError(err) {
		// Resent: the first copy arrived, but its answer may not have.
		existing, findErr := r.client.LocationLog.Query().
			Where(entlocation.DeviceID(deviceID), entlocation.TakenAt(location.TakenAt)).
			Only(ctx)
		if findErr != nil {
			return nil, err
		}
		row, err = existing, nil
	}
	if err != nil {
		return nil, err
	}
	stored := toLocation(row)
	return &stored, nil
}

func (r *entRepository) DeviceOwned(ctx context.Context, ownerID string, deviceID uuid.UUID) (bool, error) {
	return r.client.Device.Query().Where(owner.Device(ownerID, deviceID)).Exist(ctx)
}

func (r *entRepository) List(ctx context.Context, deviceID uuid.UUID, limit int) ([]Location, error) {
	rows, err := r.client.LocationLog.Query().
		Where(entlocation.DeviceID(deviceID)).
		Order(entlocation.ByTakenAt(entsql.OrderDesc())).
		Limit(limit).
		All(ctx)
	if err != nil {
		return nil, err
	}
	locations := make([]Location, 0, len(rows))
	for _, row := range rows {
		locations = append(locations, toLocation(row))
	}
	return locations, nil
}

func toLocation(row *ent.LocationLog) Location {
	return Location{
		ID: row.ID, Lat: row.Lat, Lon: row.Lon, Address: row.Address,
		Source: string(row.Source), TakenAt: row.TakenAt, CreatedAt: row.CreatedAt,
	}
}
