package schema

import (
	"time"

	"entgo.io/ent"
	entschema "entgo.io/ent/schema"
	"entgo.io/ent/schema/field"
	"github.com/google/uuid"
)

// Admin is someone who may use the admin routes. A row starts as an
// invitation by email; the first visit ties it to a Clerk user.
type Admin struct {
	ent.Schema
}

// Fields of the Admin.
func (Admin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(uuid.New).
			Immutable().
			Comment("Primary key"),
		field.String("email").
			NotEmpty().
			MaxLen(320).
			Immutable().
			Unique().
			Comment("Lowercase email the admin was invited with"),
		field.String("clerk_user_id").
			Optional().
			Nillable().
			Unique().
			Comment("Clerk user id, set on the first visit; null while the invitation is open"),
		field.String("clerk_invitation_id").
			Optional().
			Nillable().
			Comment("Clerk invitation sent to someone without an account; null when none was needed"),
		field.String("invited_by").
			Optional().
			Nillable().
			Immutable().
			Comment("Email of the admin who sent the invitation; null for the seeded admin"),
		field.Time("joined_at").
			Optional().
			Nillable().
			Comment("When the admin first used their access"),
		field.Time("created_at").
			Default(time.Now).
			Immutable().
			Comment("When the invitation was made"),
	}
}

// Annotations of the Admin. The comment describes the table in the
// database diagram (cmd/erdgen).
func (Admin) Annotations() []entschema.Annotation {
	return []entschema.Annotation{
		entschema.Comment("People who may use the admin pages. A row starts as an invitation by email; the first visit ties it to a Clerk user."),
	}
}
