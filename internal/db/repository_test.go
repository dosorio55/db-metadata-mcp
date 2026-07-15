package db

import (
	"context"
	"fmt"
	"os"
	"strings"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/metadata"
)

func TestCatalogRepositoryRejectsInvalidOrDisallowedInputsBeforeDBAccess(t *testing.T) {
	allowlist, err := config.ParseSchemaAllowlistEntries([]string{"public", "app"})
	if err != nil {
		t.Fatalf("ParseSchemaAllowlistEntries() error = %v", err)
	}
	repo := NewCatalogRepository(nil, time.Second, allowlist)
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
		want string
	}{
		{name: "list tables rejects invalid schema", call: func() error {
			_, err := repo.ListTables(ctx, metadata.ListTablesRequest{Schema: "public;drop"})
			return err
		}, want: "invalid"},
		{name: "describe table rejects disallowed schema", call: func() error {
			_, err := repo.DescribeTable(ctx, metadata.DescribeTableRequest{Schema: "private", Table: "orders"})
			return err
		}, want: "not allowed"},
		{name: "relationships rejects invalid table", call: func() error {
			_, err := repo.GetTableRelationships(ctx, metadata.GetTableRelationshipsRequest{Schema: "app", Table: "orders;drop"})
			return err
		}, want: "invalid"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("repository error = %v, want %q rejection before DB access", err, tt.want)
			}
		})
	}
}

func TestCatalogRepositoryOptionalPostgresMetadataMapping(t *testing.T) {
	dbURL := os.Getenv("DB_METADATA_MCP_TEST_DB_URL")
	if strings.TrimSpace(dbURL) == "" {
		t.Skip("set DB_METADATA_MCP_TEST_DB_URL to run PostgreSQL catalog mapping test")
	}

	ctx := context.Background()
	pool, err := pgxpool.New(ctx, dbURL)
	if err != nil {
		t.Fatalf("pgxpool.New() error = %v", err)
	}
	t.Cleanup(pool.Close)

	schema := fmt.Sprintf("app_%d", time.Now().UnixNano())
	_, err = pool.Exec(ctx, fmt.Sprintf(`
		CREATE SCHEMA %s;
		CREATE TABLE %s.authors (id integer PRIMARY KEY, name text NOT NULL);
		CREATE TABLE %s.books (id integer PRIMARY KEY, author_id integer NOT NULL REFERENCES %s.authors(id), title text);
		CREATE INDEX books_title_idx ON %s.books(title);
	`, schema, schema, schema, schema, schema))
	if err != nil {
		t.Fatalf("create test catalog objects: %v", err)
	}
	t.Cleanup(func() {
		_, _ = pool.Exec(context.Background(), fmt.Sprintf("DROP SCHEMA IF EXISTS %s CASCADE", schema))
	})

	allowlist, err := config.ParseSchemaAllowlistEntries([]string{schema})
	if err != nil {
		t.Fatalf("ParseSchemaAllowlistEntries() error = %v", err)
	}
	repo := NewCatalogRepository(pool, 3*time.Second, allowlist)

	schemas, err := repo.ListSchemas(ctx)
	if err != nil {
		t.Fatalf("ListSchemas() error = %v", err)
	}
	if !containsSchema(schemas, schema) || containsSchema(schemas, "pg_catalog") || containsSchema(schemas, "information_schema") {
		t.Fatalf("ListSchemas() = %#v, want allowlisted schema only and no system schemas", schemas)
	}

	tables, err := repo.ListTables(ctx, metadata.ListTablesRequest{Schema: schema})
	if err != nil {
		t.Fatalf("ListTables() error = %v", err)
	}
	if !containsTable(tables, schema, "authors") || !containsTable(tables, schema, "books") {
		t.Fatalf("ListTables() = %#v, want authors and books", tables)
	}

	desc, err := repo.DescribeTable(ctx, metadata.DescribeTableRequest{Schema: schema, Table: "books"})
	if err != nil {
		t.Fatalf("DescribeTable() error = %v", err)
	}
	if desc.Schema != schema || desc.Name != "books" || !containsColumn(desc.Columns, "author_id") || len(desc.Constraints) == 0 || !containsIndex(desc.Indexes, "books_title_idx") {
		t.Fatalf("DescribeTable() = %#v, want normalized columns, constraints, and indexes", desc)
	}

	rels, err := repo.GetTableRelationships(ctx, metadata.GetTableRelationshipsRequest{Schema: schema, Table: "books"})
	if err != nil {
		t.Fatalf("GetTableRelationships() error = %v", err)
	}
	if !containsRelationship(rels, schema, "books", "authors") {
		t.Fatalf("GetTableRelationships() = %#v, want books -> authors FK", rels)
	}
}

func TestCatalogQueriesRemainReadOnlyParameterizedCatalogQueries(t *testing.T) {
	queries := map[string]string{
		"ListSchemasQuery":              ListSchemasQuery,
		"ListTablesQuery":               ListTablesQuery,
		"DescribeTableColumnsQuery":     DescribeTableColumnsQuery,
		"DescribeTableConstraintsQuery": DescribeTableConstraintsQuery,
		"DescribeTableIndexesQuery":     DescribeTableIndexesQuery,
		"TableRelationshipsQuery":       TableRelationshipsQuery,
		"TableExistsQuery":              TableExistsQuery,
	}
	for name, query := range queries {
		t.Run(name, func(t *testing.T) {
			lower := strings.ToLower(query)
			for _, forbidden := range []string{"insert ", "update ", "delete ", "drop ", "alter ", "create ", "truncate ", "execute ", "copy "} {
				if strings.Contains(lower, forbidden) {
					t.Fatalf("%s contains write/arbitrary-SQL token %q: %s", name, forbidden, query)
				}
			}
			if strings.Contains(lower, " from ") && !strings.Contains(query, "$1") {
				t.Fatalf("%s has a catalog query without parameter placeholders: %s", name, query)
			}
		})
	}
}

func containsSchema(schemas []metadata.SchemaSummary, name string) bool {
	for _, schema := range schemas {
		if schema.Name == name {
			return true
		}
	}
	return false
}

func containsTable(tables []metadata.TableSummary, schemaName, tableName string) bool {
	for _, table := range tables {
		if table.Schema == schemaName && table.Name == tableName {
			return true
		}
	}
	return false
}

func containsColumn(columns []metadata.ColumnDescription, name string) bool {
	for _, column := range columns {
		if column.Name == name {
			return true
		}
	}
	return false
}

func containsIndex(indexes []metadata.IndexSummary, name string) bool {
	for _, index := range indexes {
		if index.Name == name {
			return true
		}
	}
	return false
}

func containsRelationship(rels []metadata.TableRelationship, schemaName, sourceTable, targetTable string) bool {
	for _, rel := range rels {
		if rel.SourceSchema == schemaName && rel.SourceTable == sourceTable && rel.TargetTable == targetTable {
			return true
		}
	}
	return false
}
