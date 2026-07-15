package dbdrivers

import (
	"context"
	"strings"
	"testing"
	"time"

	"db-metadata-mcp/internal/store"
)

func TestPostgresFactoryRejectsUnsupportedDriver(t *testing.T) {
	factory := NewPostgresFactory(time.Second, 4)

	_, err := factory.Open(context.Background(), store.DatabaseRecord{ID: "legacy", Driver: store.Driver("mysql")})
	if err == nil || !strings.Contains(err.Error(), `unsupported driver "mysql"`) {
		t.Fatalf("Open() error = %v, want unsupported driver rejection", err)
	}
}

func TestPostgresFactoryRequiresRecordOrDefaultMaxConns(t *testing.T) {
	factory := NewPostgresFactory(time.Second, 0)

	_, err := factory.Open(context.Background(), store.DatabaseRecord{
		ID:            "analytics",
		Driver:        store.DriverPostgres,
		ConnectionURL: "postgres://user:pass@localhost/analytics",
		MaxConns:      0,
	})
	if err == nil || !strings.Contains(err.Error(), "no valid max connections setting") {
		t.Fatalf("Open() error = %v, want explicit max-conns validation error", err)
	}
}
