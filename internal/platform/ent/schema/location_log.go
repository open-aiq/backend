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

// LocationLog is one place a device has been. The entry with the newest
// taken_at is the device's current location, whatever order entries arrive in.
type LocationLog struct {
	ent.Schema
}

// Fields of the LocationLog.
func (LocationLog) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Immutable().
			Comment("Primary key"),
		field.UUID("device_id", uuid.UUID{}).
			Immutable().
			Comment("Internal id of the device that was there"),
		field.Float("lat").
			Min(-90).
			Max(90).
			Immutable().
			Comment("Latitude in degrees"),
		field.Float("lon").
			Min(-180).
			Max(180).
			Immutable().
			Comment("Longitude in degrees"),
		// MaxLen counts bytes; the API allows 200 characters.
		field.String("address").
			Optional().
			Nillable().
			MaxLen(800).
			Immutable().
			Comment("Postal address, shown to the owner only; null when only coordinates are known"),
		field.Enum("source").
			Values("monitor", "app").
			Immutable().
			Comment("Who sent the entry: the monitor itself, or its owner's app"),
		field.Time("taken_at").
			Immutable().
			Comment("When the app took the location"),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("When the backend received the entry"),
	}
}

// Edges of the LocationLog.
func (LocationLog) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("device", Device.Type).
			Ref("location_logs").
			Field("device_id").
			Unique().
			Required().
			Immutable(),
		edge.To("readings", DeviceReading.Type).
			Annotations(entsql.OnDelete(entsql.SetNull)),
	}
}

// Indexes of the LocationLog.
func (LocationLog) Indexes() []ent.Index {
	return []ent.Index{
		// Finds the current entry, and makes a resent entry a no-op.
		index.Fields("device_id", "taken_at").
			Unique(),
	}
}

// Annotations of the LocationLog. The comment describes the table in the
// database diagram (cmd/erdgen).
func (LocationLog) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entschema.Comment("Places a monitor has been. The entry with the newest taken_at is where it is now."),
	}
}
