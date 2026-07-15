package config

import (
	"fmt"
	"regexp"
	"slices"
	"strings"
)

var schemaNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

var systemSchemas = []string{
	"information_schema",
	"pg_catalog",
	"pg_toast",
}

type SchemaAllowlist struct {
	IncludeAllNonSystem bool
	Schemas             []string
}

// ParseSchemaAllowlistEntries returns a SchemaAllowlist from JSON schemaAllowlist entries.
// Contract: ["*"] means all visible non-system schemas; otherwise each entry is a concrete non-system schema name.
func ParseSchemaAllowlistEntries(entries []string) (SchemaAllowlist, error) {
	if len(entries) == 0 {
		return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist is required")
	}

	trimmed := strings.TrimSpace(entries[0])
	if len(entries) == 1 && trimmed == "" {
		return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist is required")
	}

	if trimmed == "*" {
		if len(entries) > 1 {
			return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist wildcard cannot be combined with schema names")
		}
		return SchemaAllowlist{IncludeAllNonSystem: true}, nil
	}

	schemas := make([]string, 0, len(entries))
	seen := map[string]struct{}{}

	for _, part := range entries {
		schema := strings.TrimSpace(part)

		if schema == "" {
			return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist contains an empty schema entry")
		}

		if schema == "*" {
			return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist wildcard cannot be combined with schema names")
		}

		if IsSystemSchema(schema) {
			return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist cannot include system schema %q", schema)
		}
		if !schemaNamePattern.MatchString(schema) {
			return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist contains invalid schema name %q", schema)
		}

		if _, ok := seen[schema]; ok {
			return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist contains duplicate schema %q", schema)
		}

		seen[schema] = struct{}{}
		schemas = append(schemas, schema)
	}

	if len(schemas) == 0 {
		return SchemaAllowlist{}, fmt.Errorf("schemaAllowlist must include at least one schema")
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
