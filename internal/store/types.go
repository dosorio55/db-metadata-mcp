package store

import (
	"context"

	"db-metadata-mcp/internal/config"
)

type Driver string

const DriverPostgres Driver = "postgres"

type DatabaseRecord struct {
	ID              string
	Name            string
	Aliases         []string
	Description     string
	Driver          Driver
	ConnectionURL   string
	SchemaAllowlist config.SchemaAllowlist
	Enabled         bool
	Hidden          bool
	MountOnStartup  bool
	MaxConns        int32
}

type DatabaseStore interface {
	List(ctx context.Context) ([]DatabaseRecord, error)
	Get(ctx context.Context, dbID string) (DatabaseRecord, error)
	Close() error
}
