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

// OtaJob tracks one owner-approved firmware update of one device.
type OtaJob struct {
	ent.Schema
}

// Fields of the OtaJob.
func (OtaJob) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Comment("Primary key"),
		field.UUID("device_id", uuid.UUID{}).
			Immutable().
			Comment("Internal id of the device being updated"),
		field.UUID("release_id", uuid.UUID{}).
			Comment("Firmware release being installed"),
		field.Enum("status").
			Values("approved", "downloading", "installing", "succeeded", "failed", "cancelled").
			Default("approved").
			Comment("approved -> downloading -> installing -> succeeded | failed; cancelled before download"),
		field.Int("progress").
			Default(0).
			Min(0).
			Max(100).
			Comment("Download progress percentage reported by the device"),
		field.String("error").
			Optional().
			Nillable().
			MaxLen(500).
			Comment("Failure reason reported by the device"),
		field.String("approved_by").
			NotEmpty().
			Comment("Clerk user id that approved the update"),
		field.Time("approved_at").
			Default(time.Now).
			Comment("When the owner approved the update"),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("When the job was created"),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Comment("When the job last changed"),
	}
}

// Edges of the OtaJob.
func (OtaJob) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("device", Device.Type).
			Ref("ota_jobs").
			Field("device_id").
			Unique().
			Required().
			Immutable(),
		edge.From("release", FirmwareRelease.Type).
			Ref("ota_jobs").
			Field("release_id").
			Unique().
			Required(),
	}
}

// Indexes of the OtaJob.
func (OtaJob) Indexes() []ent.Index {
	return []ent.Index{
		// The latest job per device drives the device's OTA status.
		index.Fields("device_id", "created_at"),
		// A device has at most one job in flight, so concurrent approvals
		// can't both start an update.
		index.Fields("device_id").
			Unique().
			Annotations(entsql.IndexWhere("status IN ('approved', 'downloading', 'installing')")).
			StorageKey("otajob_device_id_active"),
	}
}

// Annotations of the OtaJob. The comment describes the table in the
// database diagram (cmd/erdgen).
func (OtaJob) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entschema.Comment("Firmware updates an owner approved, each for one monitor and one release."),
	}
}
