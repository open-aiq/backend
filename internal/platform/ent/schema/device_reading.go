package schema

import (
	"time"

	"entgo.io/ent"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// DeviceReading holds the schema definition for a full sensor reading uploaded
// by a device: particulate matter, calculated AQI and temperature, pointing at
// the location the device had. One row per device upload.
type DeviceReading struct {
	ent.Schema
}

// Fields of the DeviceReading.
func (DeviceReading) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("device_id", uuid.UUID{}).
			Immutable().
			Comment("Internal id of the device that uploaded this reading"),
		field.Float("pm1_0").
			Min(0).
			StructTag(`json:"pm1_0"`).
			Comment("PM1.0 concentration (µg/m³)"),
		field.Float("pm2_5").
			Min(0).
			StructTag(`json:"pm2_5"`).
			Comment("PM2.5 concentration (µg/m³)"),
		field.Float("pm10_0").
			Min(0).
			StructTag(`json:"pm10_0"`).
			Comment("PM10 concentration (µg/m³)"),
		field.String("pms_provider").
			NotEmpty().
			Comment(`Particulate matter sensor model, e.g. "pms5003"`),
		field.Int("aqi").
			NonNegative().
			Comment("Device-calculated Air Quality Index (US EPA scale; can exceed 500 in extreme pollution)"),
		field.Float("temperature").
			Comment("Temperature (°C)"),
		field.Float("humidity").
			Min(0).
			Max(100).
			Comment("Relative humidity (%)"),
		field.Float("heat_index").
			Comment("Heat index / feels-like temperature (°C)"),
		field.String("temperature_provider").
			NotEmpty().
			Comment(`Temperature sensor model, e.g. "sht30"`),
		field.Int64("location_log_id").
			Optional().
			Nillable().
			Immutable().
			Comment("Where the device was when the reading arrived; null if it had no location"),
		// lat, lon and location_provider are no longer written or read:
		// location_log_id replaced them. Drop them in the next release.
		field.Float("lat").
			Optional().
			Nillable().
			Min(-90).
			Max(90).
			Comment("No longer written; location_log_id replaced it. Latitude in older readings"),
		field.Float("lon").
			Optional().
			Nillable().
			Min(-180).
			Max(180).
			Comment("No longer written; location_log_id replaced it. Longitude in older readings"),
		field.String("location_provider").
			Optional().
			Comment(`No longer written; location_log_id replaced it. Source of the location in older readings, e.g. "mobile"`),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("When the row was inserted"),
	}
}

// Edges of the DeviceReading.
func (DeviceReading) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("device", Device.Type).
			Ref("readings").
			Field("device_id").
			Unique().
			Required().
			Immutable(),
		edge.From("location_log", LocationLog.Type).
			Ref("readings").
			Field("location_log_id").
			Unique().
			Immutable(),
	}
}

// Indexes of the DeviceReading.
func (DeviceReading) Indexes() []ent.Index {
	return []ent.Index{
		// Time-series queries (current / historical) filter and sort by created_at.
		index.Fields("created_at"),
		// Per-device time-series queries.
		index.Fields("device_id", "created_at"),
		// Deleting a location log looks up the readings that point at it.
		index.Fields("location_log_id"),
	}
}

// Annotations of the DeviceReading. The comment describes the table in the
// database diagram (cmd/erdgen).
func (DeviceReading) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entschema.Comment("Air quality and climate measurements a monitor uploaded."),
	}
}
