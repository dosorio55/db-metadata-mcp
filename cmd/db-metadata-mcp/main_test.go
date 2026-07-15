package main

import (
	"os"
	"path/filepath"
	"strings"
	"testing"

	"db-metadata-mcp/internal/config"
)

func TestLoadConfigFailsFastWithoutLeakingSecrets(t *testing.T) {
	secretURL := "postgres://user:super-secret-password@localhost:5432/db"
	contents := `{
		"serverName": "test",
		"databases": [
			{
				"name": "demo",
				"url": "` + secretURL + `",
				"schemaAllowlist": []
			}
		]
	}`

	path := filepath.Join(t.TempDir(), "db-metadata-mcp.json")
	if err := os.WriteFile(path, []byte(contents), 0o600); err != nil {
		t.Fatalf("write test config: %v", err)
	}

	_, err := config.LoadFromFile(path)
	if err == nil {
		t.Fatalf("LoadFromFile() succeeded, want fail-fast schemaAllowlist error")
	}
	if !strings.Contains(err.Error(), "schemaAllowlist") {
		t.Fatalf("LoadFromFile() error = %v, want schemaAllowlist startup error", err)
	}
	if strings.Contains(err.Error(), secretURL) || strings.Contains(err.Error(), "super-secret-password") {
		t.Fatalf("LoadFromFile() leaked secret in error: %v", err)
	}
}
