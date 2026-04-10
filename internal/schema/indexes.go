package schema

import (
	"entgo.io/ent"
	"entgo.io/ent/schema/index"
)

func (AttendanceEvent) Indexes() []ent.Index {
	return []ent.Index{
		// Idempotency: A specific action can only be recorded once per tenant
		index.Fields("tenant_id", "idempotency_key").
			Unique(),
		// Query Optimization: Fast retrieval of an employee's history
		index.Fields("tenant_id", "employee_id", "occurred_at"),
	}
}

func (WebhookOutbox) Indexes() []ent.Index {
	return []ent.Index{
		// Dispatch Optimization: Fast polling for the egress workers (if not exclusively using CDC)
		index.Fields("status", "created_at"),
	}
}
