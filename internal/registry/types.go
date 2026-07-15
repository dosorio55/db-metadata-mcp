package registry

import (
	"context"
	"time"

	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/store"
)

type MountedRepository struct {
	Repository db.MetadataRepository
	Close      func()
}

type RepositoryFactory interface {
	Open(ctx context.Context, record store.DatabaseRecord) (MountedRepository, error)
}

type MountStatus struct {
	DBID        string    `json:"db_id"`
	Mounted     bool      `json:"mounted"`
	LastError   string    `json:"last_error,omitempty"`
	LastChecked time.Time `json:"last_checked"`
}
