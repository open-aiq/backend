package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/edge"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"github.com/google/uuid"
)

// Device holds the schema definition for a registered air quality device.
type Device struct {
	ent.Schema
}

// Fields of the Device.
func (Device) Fields() []ent.Field {
	return []ent.Field{
		// Primary key. It's the "id" the API returns and uses in paths such as
		// /devices/{id}; the device itself authenticates with device_id.
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Comment("Primary key; the id used in API paths such as /devices/{id}"),
		// Public, opaque device identifier that clients integrate against,
		// e.g. "dev_9f1c8a3b...". Independent from the internal PK so it can be
		// reissued later without touching foreign keys.
		field.String("device_id").
			NotEmpty().
			Immutable().
			Unique().
			Comment(`Public device identifier, e.g. "dev_<uuid>"; the device_id in other tables is this table's id instead`),
		field.String("name").
			NotEmpty().
			Comment("Human-readable device name"),
		field.String("owner_id").
			Optional().
			Nillable().
			Comment("Clerk user id that owns the device; unset for legacy devices, which private APIs never show"),
		field.Bool("is_outdoor").
			Default(false).
			Comment("Whether the device is installed outdoors"),
		field.Bool("is_public").
			Default(false).
			Comment("Whether the owner shares this device's data publicly"),
		field.Bool("is_location_public").
			Default(false).
			Comment("Whether the owner explicitly shares the device's exact telemetry location publicly"),
		field.String("firmware_version").
			Optional().
			Nillable().
			MaxLen(32).
			Comment("Firmware version last reported in the X-Firmware-Version header; null until the device reports one"),
		field.Enum("screen").
			Values("sh1106", "ssd1306").
			Optional().
			Nillable().
			Comment("Screen controller last reported in the X-Screen header; null until the device reports one, and then treated as sh1106"),
		field.String("device_key").
			NotEmpty().
			Sensitive().
			Comment(`Hex SHA-256 digest of the secret device key ("sk_<random>"); the raw key is shown once at creation/rotation and never stored`),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("When the device was registered"),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Comment("When the device was last updated"),
	}
}

// Edges of the Device.
func (Device) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("readings", DeviceReading.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("ota_jobs", OtaJob.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("logs", DeviceLog.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
		edge.To("location_logs", LocationLog.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Indexes of the Device.
func (Device) Indexes() []ent.Index {
	return []ent.Index{
		// Listings are ordered by registration time.
		index.Fields("created_at"),
		index.Fields("owner_id", "created_at"),
	}
}

// Annotations of the Device. The comment describes the table in the
// database diagram (cmd/erdgen).
func (Device) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entschema.Comment("Registered air quality monitors. Almost everything else belongs to one."),
	}
}
