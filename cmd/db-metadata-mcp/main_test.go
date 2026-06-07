package main

import (
	"context"
	"strings"
	"testing"
)

func TestRunFailsFastOnAllowlistWithoutLeakingDBURL(t *testing.T) {
	secretURL := "postgres://user:super-secret-password@localhost/db"
	t.Setenv("DB_URL", secretURL)
	t.Setenv("DB_SCHEMA_ALLOWLIST", "")
	t.Setenv("MCP_SERVER_NAME", "")
	t.Setenv("DB_MAX_QUERY_TIMEOUT_MS", "")

	err := run(context.Background())
	if err == nil {
		t.Fatalf("run() succeeded, want fail-fast allowlist error")
	}
	if !strings.Contains(err.Error(), "DB_SCHEMA_ALLOWLIST") {
		t.Fatalf("run() error = %v, want allowlist startup error", err)
	}
	if strings.Contains(err.Error(), secretURL) || strings.Contains(err.Error(), "super-secret-password") {
		t.Fatalf("run() leaked DB_URL secret in error: %v", err)
	}
}
