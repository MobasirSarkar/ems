package types

import (
	"database/sql/driver"
	"encoding/json"
	"errors"
	"fmt"
	"io"

	"entgo.io/contrib/entgql"
	"entgo.io/ent"
	"entgo.io/ent/dialect"
	"entgo.io/ent/schema/field"
	"github.com/99designs/gqlgen/graphql"
)

type JSON json.RawMessage

// NullableJSON creates a JSON/JSONB field usable in Ent + GraphQL
func NullableJSON(name string, nullable bool) ent.Field {
	f := field.Other(name, &JSON{}).
		SchemaType(map[string]string{
			dialect.MySQL:    "json",
			dialect.Postgres: "jsonb",
		}).
		Annotations(entgql.Type("JSON"))

	if nullable {
		return f.Optional().Nillable()
	}

	return f
}

// Scan implements sql.Scanner
func (j *JSON) Scan(value any) error {
	if value == nil {
		*j = nil
		return nil
	}

	switch v := value.(type) {
	case []byte:
		*j = JSON(v)
		return nil
	case string:
		*j = JSON([]byte(v))
		return nil
	default:
		return fmt.Errorf("unsupported JSON type: %T", value)
	}
}

// Value implements driver.Valuer
func (j JSON) Value() (driver.Value, error) {
	if len(j) == 0 {
		return nil, nil
	}
	return json.RawMessage(j).MarshalJSON()
}

// UnmarshalGQL implements graphql.Unmarshaler
func (j *JSON) UnmarshalGQL(v any) error {
	b, err := json.Marshal(v)
	if err != nil {
		return errors.New("invalid JSON value")
	}
	*j = JSON(b)
	return nil
}

// MarshalGQL implements graphql.Marshaler
func (j JSON) MarshalGQL(w io.Writer) {
	if len(j) == 0 {
		_, _ = w.Write([]byte("null"))
		return
	}
	_, _ = w.Write(j)
}

// Ensure interface compliance at compile time
var (
	_ driver.Valuer       = JSON{}
	_ graphql.Marshaler   = JSON{}
	_ graphql.Unmarshaler = (*JSON)(nil)
)
