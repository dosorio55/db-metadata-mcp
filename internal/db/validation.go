package db

import (
	"fmt"
	"regexp"

	"db-metadata-mcp/internal/config"
)

var identifierPattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_]*$`)

func ValidateIdentifier(identifier string) error {
	if !identifierPattern.MatchString(identifier) {
		return fmt.Errorf("identifier %q is invalid", identifier)
	}

	return nil
}

func ValidateSchemaAccess(allowlist config.SchemaAllowlist, schema string) error {
	if err := ValidateIdentifier(schema); err != nil {
		return err
	}
	if !allowlist.Permits(schema) {
		return fmt.Errorf("schema %q is not allowed", schema)
	}

	return nil
}

func ValidateTableAccess(allowlist config.SchemaAllowlist, schema string, table string) error {
	if err := ValidateSchemaAccess(allowlist, schema); err != nil {
		return err
	}
	if err := ValidateIdentifier(table); err != nil {
		return err
	}

	return nil
}
