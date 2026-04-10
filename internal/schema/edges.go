package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/edge"
)

func (Tenant) Edges() []ent.Edge {
	return []ent.Edge{
		edge.To("attendance_events", AttendanceEvent.Type),
		edge.To("outbox_events", WebhookOutbox.Type),
	}
}

func (AttendanceEvent) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).
			Ref("attendance_events").
			Field("tenant_id").
			Unique().
			Required().
			Immutable(),
	}
}

func (WebhookOutbox) Edges() []ent.Edge {
	return []ent.Edge{
		edge.From("tenant", Tenant.Type).
			Ref("outbox_events").
			Field("tenant_id").
			Unique().
			Required().
			Immutable(),
	}
}
