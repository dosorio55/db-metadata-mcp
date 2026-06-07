package config

import (
	"fmt"
	"slices"
	"strings"
)

// Q: why this? whjy not allowing this schema?
var systemSchemas = []string{
	"information_schema",
	"pg_catalog",
	"pg_toast",
}

type SchemaAllowlist struct {
	IncludeAllNonSystem bool
	Schemas             []string
}

func ParseSchemaAllowlist(raw string) (SchemaAllowlist, error) {
	trimmed := strings.TrimSpace(raw)

	if trimmed == "" {
		return SchemaAllowlist{}, fmt.Errorf("DB_SCHEMA_ALLOWLIST is required")
	}

	if trimmed == "*" {
		return SchemaAllowlist{IncludeAllNonSystem: true}, nil
	}

	parts := strings.Split(trimmed, ",")
	schemas := make([]string, 0, len(parts))
	seen := map[string]struct{}{}

	for _, part := range parts {
		schema := strings.TrimSpace(part)

		if schema == "" {
			return SchemaAllowlist{}, fmt.Errorf("DB_SCHEMA_ALLOWLIST contains an empty schema entry")
		}

		if IsSystemSchema(schema) {
			return SchemaAllowlist{}, fmt.Errorf("DB_SCHEMA_ALLOWLIST cannot include system schema %q", schema)
		}

		if _, ok := seen[schema]; ok {
			continue
		}

		seen[schema] = struct{}{}
		schemas = append(schemas, schema)
	}

	if len(schemas) == 0 {
		return SchemaAllowlist{}, fmt.Errorf("DB_SCHEMA_ALLOWLIST must include at least one schema")
	}

	return SchemaAllowlist{Schemas: schemas}, nil
}

func (a SchemaAllowlist) Permits(schema string) bool {
	if IsSystemSchema(schema) {
		return false
	}

	if a.IncludeAllNonSystem {
		return schema != ""
	}

	return slices.Contains(a.Schemas, schema)
}

func (a SchemaAllowlist) IsWildcard() bool {
	return a.IncludeAllNonSystem
}

func IsSystemSchema(schema string) bool {
	return slices.Contains(systemSchemas, schema) || strings.HasPrefix(schema, "pg_")
}
