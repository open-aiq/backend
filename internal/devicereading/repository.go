package devicereading

import (
	"context"

	"github.com/google/uuid"

	"go-aiq-backend/internal/platform/ent"
)

// NewReading is one reading to store. Lat, Lon and LocationProvider are set
// together or not at all.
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
	Lat                 *float64
	Lon                 *float64
	LocationProvider    string
}

// Repository defines the data access interface for device readings.
type Repository interface {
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

	if reading.Lat != nil && reading.Lon != nil {
		create.
			SetLat(*reading.Lat).
			SetLon(*reading.Lon).
			SetLocationProvider(reading.LocationProvider)
	}

	return create.Save(ctx)
}
