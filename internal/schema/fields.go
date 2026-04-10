package schema

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/schema/field"
	types "github.com/MobasirSarkar/ems/pkg/fields"
	"github.com/google/uuid"
)

func (Tenant) Fields() []ent.Field {
	return []ent.Field{
		field.String("name").NotEmpty(),
		field.String("webhook_secret").
			NotEmpty().
			Sensitive(),
	}
}

func (AttendanceEvent) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tenant_id", uuid.UUID{}).
			Immutable(),
		field.UUID("employee_id", uuid.UUID{}).
			Immutable(),
		field.Enum("event_type").
			Values("CLOCK_IN", "CLOCK_OUT", "BREAK_START", "BREAK_END").
			Immutable(),
		types.NullableJSON("event_payload", true),
		field.String("idempotency_key").
			NotEmpty().
			Immutable(),
		field.UUID("actor_id", uuid.UUID{}).
			Immutable(),
		field.Time("occurred_at").
			Immutable().
			Annotations(
				entgql.OrderField("OCCURRED_AT"),
			),
	}
}

func (WebhookOutbox) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("tenant_id", uuid.UUID{}).
			Immutable(),
		field.String("event_type").
			NotEmpty().
			Immutable(),

		types.NullableJSON("payload", false),
		types.NullableJSON("headers", true),

		field.Enum("status").
			Values("PENDING", "DISPATCHED", "FAILED", "POISON_PILL").
			Default("PENDING"),

		field.Int("retry_count").
			Default(0),
	}
}
