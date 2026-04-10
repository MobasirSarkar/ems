package mixin

import (
	"time"

	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema/field"
	"entgo.io/ent/schema/index"
	"entgo.io/ent/schema/mixin"
	"github.com/google/uuid"
)

type Mixin struct {
	mixin.Schema
}

func (Mixin) Fields() []ent.Field {
	return []ent.Field{
		field.UUID("id", uuid.UUID{}).
			Default(func() uuid.UUID {
				id, err := uuid.NewV7()
				if err != nil {
					panic(err) // safe: should never fail
				}
				return id
			}).
			Immutable().
			Annotations(
				entgql.OrderField("ID"),
			).
			Unique(),

		field.Time("created_at").
			Immutable().
			Default(time.Now).
			Annotations(
				entgql.OrderField("CREATED_AT"),
				entsql.Default("now()"),
			),

		field.Time("updated_at").
			Default(time.Now).
			UpdateDefault(time.Now).
			Annotations(
				entgql.OrderField("UPDATED_AT"),
				entsql.Default("now()"),
			),
		field.Time("deleted_at").
			Optional().
			Nillable().
			Annotations(
				entgql.OrderField("DELETED_AT"),
			),

		field.Bool("is_system_record").
			Default(false).
			Immutable().
			Annotations(
				entgql.Skip(entgql.SkipAll),
			),
	}
}

func (Mixin) Indexes() []ent.Index {
	return []ent.Index{
		index.Fields("created_at"),
		index.Fields("deleted_at"),
		index.Fields("deleted_at", "created_at"),
		index.Fields("is_system_record"),
	}
}
