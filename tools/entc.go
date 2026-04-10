//go:build ignore
// +build ignore

package main

import (
	"log"

	"entgo.io/contrib/entgql"
	"entgo.io/ent/entc"
	"entgo.io/ent/entc/gen"
)

func main() {
	ex, err := entgql.NewExtension(
		entgql.WithSchemaGenerator(),
		entgql.WithSchemaPath("./internal/gen/graphql/ent.graphql"),
		entgql.WithConfigPath("./tools/gqlgen.yml"),
		entgql.WithWhereInputs(true),
		entgql.WithNodeDescriptor(true),
	)
	if err != nil {
		log.Fatalf("creating entgql extension: %v", err)
	}

	opts := []entc.Option{
		entc.Extensions(ex),
		entc.FeatureNames("privacy", "schema/snapshot"),
	}

	if err := entc.Generate("./internal/schema", &gen.Config{
		Target: "./internal/gen/ent",
	}, opts...); err != nil {
		log.Fatalf("running ent codegen: %v", err)
	}
}
