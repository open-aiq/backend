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

// FirmwareRelease is a published device firmware image that devices can be
// updated to over the air. The binary itself is hosted elsewhere (e.g. a GitHub
// release asset); only its metadata is stored.
type FirmwareRelease struct {
	ent.Schema
}

// Fields of the FirmwareRelease.
func (FirmwareRelease) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Comment("Primary key"),
		field.String("version").
			NotEmpty().
			MaxLen(32).
			Immutable().
			Comment(`Semantic version without a leading "v", e.g. "0.2.0"`),
		field.Enum("screen").
			Values("sh1106", "ssd1306").
			Default("sh1106").
			Immutable().
			Comment("Screen controller the image is built for"),
		field.String("url").
			NotEmpty().
			MaxLen(2048).
			Immutable().
			Comment("HTTPS URL of the OTA app image (.bin)"),
		field.String("sha256").
			NotEmpty().
			MaxLen(64).
			Immutable().
			Comment("Lowercase hex SHA-256 of the image"),
		field.Int64("size").
			Positive().
			Immutable().
			Comment("Image size in bytes"),
		field.Text("notes").
			Default("").
			Comment("Release notes shown to the owner before approving"),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("When the release was registered"),
	}
}

// Indexes of the FirmwareRelease.
func (FirmwareRelease) Indexes() []ent.Index {
	return []ent.Index{
		// One image per version and screen.
		index.Fields("version", "screen").Unique(),
	}
}

// Edges of the FirmwareRelease.
func (FirmwareRelease) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("ota_jobs", OtaJob.Type).
			Annotations(entsql.OnDelete(entsql.Cascade)),
	}
}

// Annotations of the FirmwareRelease. The comment describes the table in the
// database diagram (cmd/erdgen).
func (FirmwareRelease) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entschema.Comment("Firmware images a monitor can install, one for each version and screen."),
	}
}
