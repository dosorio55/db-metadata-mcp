package db

import (
	"testing"

	"db-metadata-mcp/internal/config"
)

func TestValidateIdentifierRejectsMalformedOrSuspiciousInput(t *testing.T) {
	for _, identifier := range []string{"", "1table", "table-name", "table.name", "table name", "users;drop", "\"users\""} {
		t.Run(identifier, func(t *testing.T) {
			if err := ValidateIdentifier(identifier); err == nil {
				t.Fatalf("ValidateIdentifier(%q) succeeded, want rejection", identifier)
			}
		})
	}

	for _, identifier := range []string{"public", "app_table", "_migration_1"} {
		t.Run("valid_"+identifier, func(t *testing.T) {
			if err := ValidateIdentifier(identifier); err != nil {
				t.Fatalf("ValidateIdentifier(%q) error = %v", identifier, err)
			}
		})
	}
}

func TestValidateSchemaAndTableAccessEnforcesAllowlistAndSystemExclusion(t *testing.T) {
	allowlist, err := config.ParseSchemaAllowlistEntries([]string{"public", "app"})
	if err != nil {
		t.Fatalf("ParseSchemaAllowlistEntries() error = %v", err)
	}

	if err := ValidateTableAccess(allowlist, "app", "orders"); err != nil {
		t.Fatalf("ValidateTableAccess(allowed) error = %v", err)
	}
	for _, schema := range []string{"private", "pg_catalog", "information_schema", "pg_temp_1"} {
		t.Run(schema, func(t *testing.T) {
			if err := ValidateSchemaAccess(allowlist, schema); err == nil {
				t.Fatalf("ValidateSchemaAccess(%q) succeeded, want rejection", schema)
			}
		})
	}
}
