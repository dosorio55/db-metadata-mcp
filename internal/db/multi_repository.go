package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/metadata"
)

type RepositoryFactory func(pool *pgxpool.Pool, timeout time.Duration, allowlist config.SchemaAllowlist) MetadataRepository

type MultiDatabaseCatalog struct {
	orderedDatabases []config.DatabaseConfig
	databases        map[string]config.DatabaseConfig
	pools            *PoolCache
	timeout          time.Duration
	factory          RepositoryFactory
}

func NewMultiDatabaseCatalog(cfg config.Config, pools *PoolCache) (*MultiDatabaseCatalog, error) {
	return NewMultiDatabaseCatalogWithFactory(cfg, pools, func(pool *pgxpool.Pool, timeout time.Duration, allowlist config.SchemaAllowlist) MetadataRepository {
		return NewCatalogRepository(pool, timeout, allowlist)
	})
}

// NewMultiDatabaseCatalogWithFactory returns an MCP-facing repository router and does not open database connections.
func NewMultiDatabaseCatalogWithFactory(cfg config.Config, pools *PoolCache, factory RepositoryFactory) (*MultiDatabaseCatalog, error) {
	if pools == nil {
		return nil, fmt.Errorf("pool cache is required")
	}
	if factory == nil {
		return nil, fmt.Errorf("repository factory is required")
	}

	databases := make(map[string]config.DatabaseConfig, len(cfg.Databases))
	for _, database := range cfg.Databases {
		databases[database.Name] = database
	}

	return &MultiDatabaseCatalog{
		orderedDatabases: append([]config.DatabaseConfig(nil), cfg.Databases...),
		databases:        databases,
		pools:            pools,
		timeout:          cfg.QueryTimeout,
		factory:          factory,
	}, nil
}

// ListDatabases returns public database summaries as {databases: []metadata.DatabaseSummary}; URL is intentionally excluded.
func (r *MultiDatabaseCatalog) ListDatabases(ctx context.Context) ([]metadata.DatabaseSummary, error) {
	result := make([]metadata.DatabaseSummary, 0, len(r.orderedDatabases))
	for _, database := range r.orderedDatabases {
		result = append(result, metadata.DatabaseSummary{Name: database.Name, Description: database.Description})
	}

	return result, nil
}

// ListSchemas returns allowed schemas for the requested database as []metadata.SchemaSummary.
func (r *MultiDatabaseCatalog) ListSchemas(ctx context.Context, request metadata.ListSchemasRequest) ([]metadata.SchemaSummary, error) {
	repository, err := r.repositoryFor(ctx, request.Database)
	if err != nil {
		return nil, err
	}

	return repository.ListSchemas(ctx)
}

// ListTables returns allowed tables for request.database/request.schema as []metadata.TableSummary.
func (r *MultiDatabaseCatalog) ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	repository, err := r.repositoryFor(ctx, request.Database)
	if err != nil {
		return nil, err
	}

	return repository.ListTables(ctx, request)
}

// DescribeTable returns normalized table metadata for request.database/request.schema/request.table.
func (r *MultiDatabaseCatalog) DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	repository, err := r.repositoryFor(ctx, request.Database)
	if err != nil {
		return metadata.TableDescription{}, err
	}

	return repository.DescribeTable(ctx, request)
}

// GetTableRelationships returns only same-database foreign-key relationships for the requested table.
func (r *MultiDatabaseCatalog) GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	repository, err := r.repositoryFor(ctx, request.Database)
	if err != nil {
		return nil, err
	}

	return repository.GetTableRelationships(ctx, request)
}

func (r *MultiDatabaseCatalog) repositoryFor(ctx context.Context, databaseName string) (MetadataRepository, error) {
	database, ok := r.databases[databaseName]
	if !ok {
		return nil, fmt.Errorf("database %q is not configured", databaseName)
	}

	pool, err := r.pools.Get(ctx, databaseName)
	if err != nil {
		return nil, err
	}

	return r.factory(pool, r.timeout, database.SchemaAllowlist), nil
}
