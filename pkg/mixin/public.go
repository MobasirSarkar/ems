package mixin

import (
	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/dialect/entsql"
	"entgo.io/ent/schema"
)

type Public struct {
	ent.Schema
}

func (Public) Mixin() []ent.Mixin {
	return []ent.Mixin{
		Mixin{},
	}
}

func (Public) Annotations() []schema.Annotation {
	return []schema.Annotation{
		entgql.RelayConnection(),
		entgql.Mutations(),
		entgql.MultiOrder(),
		entsql.Schema("public"),
	}
}
