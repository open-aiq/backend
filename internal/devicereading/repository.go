package devicereading

import (
	"context"
	"fmt"

	entsql "entgo.io/ent/dialect/sql"
	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
	entlocation "go-aiq-backend/internal/platform/ent/locationlog"
)

// NewReading is one reading to store.
type NewReading struct {
	DeviceID            uuid.UUID
	PM10                float64
	PM25                float64
	PM100               float64
	PMSProvider         string
	AQI                 int
	Temperature         float64
	Humidity            float64
	HeatIndex           float64
	TemperatureProvider string
}

// Repository defines the data access interface for device readings.
type Repository interface {
	// Create stores a reading against the device's current location, the log
	// entry with the newest taken_at, or none if the device has no location.
	Create(ctx context.Context, reading NewReading) (*ent.DeviceReading, error)
}

// entRepository is an Ent-backed implementation of Repository.
type entRepository struct {
	client *ent.Client
}

// NewEntRepository creates a device reading repository backed by the Ent client.
func NewEntRepository(client *ent.Client) Repository {
	return &entRepository{client: client}
}

func (r *entRepository) Create(ctx context.Context, reading NewReading) (*ent.DeviceReading, error) {
	create := r.client.DeviceReading.
		Create().
		SetDeviceID(reading.DeviceID).
		SetPm10(reading.PM10).
		SetPm25(reading.PM25).
		SetPm100(reading.PM100).
		SetPmsProvider(reading.PMSProvider).
		SetAqi(reading.AQI).
		SetTemperature(reading.Temperature).
		SetHumidity(reading.Humidity).
		SetHeatIndex(reading.HeatIndex).
		SetTemperatureProvider(reading.TemperatureProvider)

	locationID, err := r.client.LocationLog.Query().
		Where(entlocation.DeviceID(reading.DeviceID)).
		Order(entlocation.ByTakenAt(entsql.OrderDesc())).
		FirstID(ctx)
	switch {
	case err == nil:
		create.SetLocationLogID(locationID)
	case !ent.IsNotFound(err):
		return nil, fmt.Errorf("current location: %w", err)
	}

	return create.Save(ctx)
}
