package db

import (
	"context"
	"encoding/json"
	"fmt"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/metadata"
)

func TestMultiDatabaseCatalogListDatabasesExposesNameAndDescriptionOnly(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", Description: "Demo DB", URL: "postgres://user:pass@localhost/demo", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
			{Name: "prod", URL: "postgres://user:pass@localhost/prod", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"app"}}},
		},
	}

	catalog, err := NewMultiDatabaseCatalogWithFactory(cfg, emptyPoolCache(t, cfg), nilRepositoryFactory)
	if err != nil {
		t.Fatalf("NewMultiDatabaseCatalogWithFactory() error = %v", err)
	}

	databases, err := catalog.ListDatabases(context.Background())
	if err != nil {
		t.Fatalf("ListDatabases() error = %v", err)
	}
	if len(databases) != 2 {
		t.Fatalf("ListDatabases() length = %d, want 2", len(databases))
	}

	for i, db := range databases {
		if db.Name != cfg.Databases[i].Name {
			t.Fatalf("databases[%d].Name = %q, want %q", i, db.Name, cfg.Databases[i].Name)
		}
		if db.Description != cfg.Databases[i].Description {
			t.Fatalf("databases[%d].Description = %q, want %q", i, db.Description, cfg.Databases[i].Description)
		}
	}

	marshaled, err := json.Marshal(databases)
	if err != nil {
		t.Fatalf("Marshal databases: %v", err)
	}
	if strings.Contains(string(marshaled), "url") || strings.Contains(string(marshaled), "password") {
		t.Fatalf("ListDatabases response leaked secrets: %s", marshaled)
	}
}

func TestMultiDatabaseCatalogRoutesRequestsByDatabase(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: 2500 * time.Millisecond,
		Databases: []config.DatabaseConfig{
			{Name: "alpha", URL: "postgres://localhost/alpha", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
			{Name: "beta", URL: "postgres://localhost/beta", SchemaAllowlist: config.SchemaAllowlist{IncludeAllNonSystem: true}},
		},
	}

	pools, err := NewPoolCacheWithFactory(cfg, func(ctx context.Context, database config.DatabaseConfig, timeout time.Duration) (*pgxpool.Pool, error) {
		return newDummyPool(ctx)
	})
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}

	factory := func(pool *pgxpool.Pool, timeout time.Duration, allowlist config.SchemaAllowlist) MetadataRepository {
		database := "alpha"
		if allowlist.IsWildcard() {
			database = "beta"
		}
		return &stubMetadataRepository{database: database, timeout: timeout, allowlist: allowlist}
	}

	catalog, err := NewMultiDatabaseCatalogWithFactory(cfg, pools, factory)
	if err != nil {
		t.Fatalf("NewMultiDatabaseCatalogWithFactory() error = %v", err)
	}
	ctx := context.Background()

	alphaSchemas, err := catalog.ListSchemas(ctx, metadata.ListSchemasRequest{Database: "alpha"})
	if err != nil {
		t.Fatalf("ListSchemas(alpha) error = %v", err)
	}
	if len(alphaSchemas) != 1 || alphaSchemas[0].Name != "alpha" {
		t.Fatalf("ListSchemas(alpha) = %#v, want alpha", alphaSchemas)
	}

	betaTables, err := catalog.ListTables(ctx, metadata.ListTablesRequest{Database: "beta", Schema: "app"})
	if err != nil {
		t.Fatalf("ListTables(beta) error = %v", err)
	}
	if len(betaTables) != 1 || betaTables[0].Name != "beta" {
		t.Fatalf("ListTables(beta) = %#v, want beta", betaTables)
	}

	alphaDesc, err := catalog.DescribeTable(ctx, metadata.DescribeTableRequest{Database: "alpha", Schema: "public", Table: "users"})
	if err != nil {
		t.Fatalf("DescribeTable(alpha) error = %v", err)
	}
	if alphaDesc.Name != "alpha" {
		t.Fatalf("DescribeTable(alpha).Name = %q, want alpha", alphaDesc.Name)
	}

	betaRels, err := catalog.GetTableRelationships(ctx, metadata.GetTableRelationshipsRequest{Database: "beta", Schema: "app", Table: "orders"})
	if err != nil {
		t.Fatalf("GetTableRelationships(beta) error = %v", err)
	}
	if len(betaRels) != 1 || betaRels[0].SourceTable != "beta" {
		t.Fatalf("GetTableRelationships(beta) = %#v, want beta", betaRels)
	}
}

func TestMultiDatabaseCatalogRejectsUnknownDatabase(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", URL: "postgres://localhost/demo", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	catalog, err := NewMultiDatabaseCatalogWithFactory(cfg, emptyPoolCache(t, cfg), nilRepositoryFactory)
	if err != nil {
		t.Fatalf("NewMultiDatabaseCatalogWithFactory() error = %v", err)
	}

	_, err = catalog.ListSchemas(context.Background(), metadata.ListSchemasRequest{Database: "missing"})
	if err == nil || err.Error() != `database "missing" is not configured` {
		t.Fatalf("ListSchemas() error = %v, want unknown database error", err)
	}
}

type stubMetadataRepository struct {
	database  string
	timeout   time.Duration
	allowlist config.SchemaAllowlist
}

func (r *stubMetadataRepository) ListSchemas(ctx context.Context) ([]metadata.SchemaSummary, error) {
	return []metadata.SchemaSummary{{Name: r.database}}, nil
}

func (r *stubMetadataRepository) ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	return []metadata.TableSummary{{Schema: request.Schema, Name: r.database, Type: "BASE TABLE"}}, nil
}

func (r *stubMetadataRepository) DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	return metadata.TableDescription{Schema: request.Schema, Name: r.database}, nil
}

func (r *stubMetadataRepository) GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	return []metadata.TableRelationship{{SourceTable: r.database}}, nil
}

func nilRepositoryFactory(pool *pgxpool.Pool, timeout time.Duration, allowlist config.SchemaAllowlist) MetadataRepository {
	return &stubMetadataRepository{}
}

func emptyPoolCache(t *testing.T, cfg config.Config) *PoolCache {
	t.Helper()
	pools, err := NewPoolCacheWithFactory(cfg, func(ctx context.Context, database config.DatabaseConfig, timeout time.Duration) (*pgxpool.Pool, error) {
		return nil, fmt.Errorf("pool opening should not happen in this test")
	})
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}
	return pools
}
