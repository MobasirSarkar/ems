// schema
package schema

import "github.com/MobasirSarkar/ems/pkg/mixin"

type Tenant struct {
	mixin.Public
}

type AttendanceEvent struct {
	mixin.Public
}

type WebhookOutbox struct {
	mixin.Public
}
