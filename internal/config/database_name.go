package config

import (
	"fmt"
	"regexp"
)

var databaseNamePattern = regexp.MustCompile(`^[A-Za-z_][A-Za-z0-9_-]*$`)

// ValidateDatabaseName returns nil when name is safe for MCP input/output and repository lookup.
// Contract: names are non-empty, unique at Config level, and contain only letters, numbers, underscore, or dash.
func ValidateDatabaseName(name string) error {
	if !databaseNamePattern.MatchString(name) {
		return fmt.Errorf("database name %q is invalid", name)
	}

	return nil
}
