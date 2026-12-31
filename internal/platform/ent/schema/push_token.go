package schema

import (
	"time"

	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
)

// PushToken is the address of one app install, used to send its signed-in
// user push notifications.
type PushToken struct {
	ent.Schema
}

// Fields of the PushToken.
func (PushToken) Fields() []ent.Field {
	return []ent.Field{
		field.Int64("id").
			Immutable(),
		field.String("token").
			NotEmpty().
			MaxLen(4096).
			Immutable().
			Unique().
			Sensitive().
			Comment("Firebase Installation ID that notifications are sent to"),
		field.String("user_id").
			NotEmpty().
			Comment("Clerk user id signed in on that install"),
		field.Enum("platform").
			Values("ios", "android"),
		field.Time("created_at").
			Default(time.Now).
			Immutable(),
		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Comment("When the app last confirmed the token"),
	}
}

// Indexes of the PushToken.
func (PushToken) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("user_id", "updated_at"),
	}
}
