package dbdrivers

import (
	"context"
	"fmt"
	"regexp"
	"strings"
	"time"

	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/registry"
	"db-metadata-mcp/internal/store"
)

type PostgresFactory struct {
	queryTimeout    time.Duration
	defaultMaxConns int32
}

var redactedConnectionURLPattern = regexp.MustCompile(`postgres(?:ql)?://[^\s'"<>]+`)

func NewPostgresFactory(queryTimeout time.Duration, defaultMaxConns int32) *PostgresFactory {
	return &PostgresFactory{queryTimeout: queryTimeout, defaultMaxConns: defaultMaxConns}
}

func (f *PostgresFactory) Open(ctx context.Context, record store.DatabaseRecord) (registry.MountedRepository, error) {
	if record.Driver != store.DriverPostgres {
		return registry.MountedRepository{}, fmt.Errorf("registered database %q uses unsupported driver %q", record.ID, record.Driver)
	}

	maxConns := record.MaxConns
	if maxConns <= 0 {
		maxConns = f.defaultMaxConns
	}
	if maxConns <= 0 {
		return registry.MountedRepository{}, fmt.Errorf("registered database %q has no valid max connections setting", record.ID)
	}

	pool, err := db.NewPool(ctx, record.ConnectionURL, f.queryTimeout, maxConns)
	if err != nil {
		return registry.MountedRepository{}, fmt.Errorf("open postgres repository for %q: %s", record.ID, sanitizeOpenError(record.ConnectionURL, err))
	}

	repository := db.NewCatalogRepository(pool, f.queryTimeout, record.SchemaAllowlist)

	return registry.MountedRepository{
		Repository: repository,
		Close:      pool.Close,
	}, nil
}

func sanitizeOpenError(connectionURL string, err error) string {
	if err == nil {
		return "unknown error"
	}

	message := err.Error()
	if connectionURL != "" {
		message = strings.ReplaceAll(message, connectionURL, "[REDACTED]")
	}
	message = redactedConnectionURLPattern.ReplaceAllString(message, "[REDACTED]")

	return message
}
