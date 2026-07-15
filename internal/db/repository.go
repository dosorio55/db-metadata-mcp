package db

import (
	"context"
	"fmt"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/metadata"
)

type MetadataRepository interface {
	ListSchemas(ctx context.Context) ([]metadata.SchemaSummary, error)
	ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error)
	DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error)
	GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error)
}

type MultiDatabaseMetadataRepository interface {
	ListDatabases(ctx context.Context) ([]metadata.DatabaseSummary, error)
	ListSchemas(ctx context.Context, request metadata.ListSchemasRequest) ([]metadata.SchemaSummary, error)
	ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error)
	DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error)
	GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error)
}

type CatalogRepository struct {
	pool      *pgxpool.Pool
	timeout   time.Duration
	allowlist config.SchemaAllowlist
}

func NewCatalogRepository(pool *pgxpool.Pool, timeout time.Duration, allowlist config.SchemaAllowlist) *CatalogRepository {
	return &CatalogRepository{pool: pool, timeout: timeout, allowlist: allowlist}
}

func (r *CatalogRepository) ListSchemas(ctx context.Context) ([]metadata.SchemaSummary, error) {
	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.pool.Query(queryCtx, ListSchemasQuery, r.allowlist.IncludeAllNonSystem, r.allowlist.Schemas)
	if err != nil {
		return nil, fmt.Errorf("list schemas query: %w", err)
	}
	defer rows.Close()

	result := make([]metadata.SchemaSummary, 0)
	for rows.Next() {
		var item metadata.SchemaSummary
		if err := rows.Scan(&item.Name); err != nil {
			return nil, fmt.Errorf("scan schema summary: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate schema summaries: %w", err)
	}

	return result, nil
}

func (r *CatalogRepository) ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	if err := ValidateSchemaAccess(r.allowlist, request.Schema); err != nil {
		return nil, err
	}

	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.pool.Query(queryCtx, ListTablesQuery, request.Schema)
	if err != nil {
		return nil, fmt.Errorf("list tables query: %w", err)
	}
	defer rows.Close()

	result := make([]metadata.TableSummary, 0)
	for rows.Next() {
		var item metadata.TableSummary
		if err := rows.Scan(&item.Schema, &item.Name, &item.Type); err != nil {
			return nil, fmt.Errorf("scan table summary: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate table summaries: %w", err)
	}

	return result, nil
}

func (r *CatalogRepository) DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	if err := ValidateTableAccess(r.allowlist, request.Schema, request.Table); err != nil {
		return metadata.TableDescription{}, err
	}
	if err := r.ensureTableExists(ctx, request.Schema, request.Table); err != nil {
		return metadata.TableDescription{}, err
	}

	columns, err := r.loadColumns(ctx, request.Schema, request.Table)
	if err != nil {
		return metadata.TableDescription{}, err
	}
	constraints, err := r.loadConstraints(ctx, request.Schema, request.Table)
	if err != nil {
		return metadata.TableDescription{}, err
	}
	indexes, err := r.loadIndexes(ctx, request.Schema, request.Table)
	if err != nil {
		return metadata.TableDescription{}, err
	}

	return metadata.TableDescription{
		Schema:      request.Schema,
		Name:        request.Table,
		Columns:     columns,
		Constraints: constraints,
		Indexes:     indexes,
	}, nil
}

func (r *CatalogRepository) GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	if err := ValidateTableAccess(r.allowlist, request.Schema, request.Table); err != nil {
		return nil, err
	}
	if err := r.ensureTableExists(ctx, request.Schema, request.Table); err != nil {
		return nil, err
	}

	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.pool.Query(queryCtx, TableRelationshipsQuery, request.Schema, request.Table, r.allowlist.IncludeAllNonSystem, r.allowlist.Schemas)
	if err != nil {
		return nil, fmt.Errorf("list table relationships query: %w", err)
	}
	defer rows.Close()

	result := make([]metadata.TableRelationship, 0)
	for rows.Next() {
		var item metadata.TableRelationship
		if err := rows.Scan(
			&item.ConstraintName,
			&item.SourceSchema,
			&item.SourceTable,
			&item.SourceColumns,
			&item.TargetSchema,
			&item.TargetTable,
			&item.TargetColumns,
		); err != nil {
			return nil, fmt.Errorf("scan table relationship: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate table relationships: %w", err)
	}

	return result, nil
}

func (r *CatalogRepository) ensureTableExists(ctx context.Context, schema string, table string) error {
	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	var exists bool
	if err := r.pool.QueryRow(queryCtx, TableExistsQuery, schema, table).Scan(&exists); err != nil {
		return fmt.Errorf("check table existence: %w", err)
	}
	if !exists {
		return fmt.Errorf("table %q.%q was not found", schema, table)
	}

	return nil
}

func (r *CatalogRepository) loadColumns(ctx context.Context, schema string, table string) ([]metadata.ColumnDescription, error) {
	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.pool.Query(queryCtx, DescribeTableColumnsQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("describe table columns query: %w", err)
	}
	defer rows.Close()

	result := make([]metadata.ColumnDescription, 0)
	for rows.Next() {
		var item metadata.ColumnDescription
		if err := rows.Scan(&item.Name, &item.DataType, &item.IsNullable, &item.DefaultValue, &item.Ordinal); err != nil {
			return nil, fmt.Errorf("scan column description: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate column descriptions: %w", err)
	}

	return result, nil
}

func (r *CatalogRepository) loadConstraints(ctx context.Context, schema string, table string) ([]metadata.ConstraintSummary, error) {
	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.pool.Query(queryCtx, DescribeTableConstraintsQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("describe table constraints query: %w", err)
	}
	defer rows.Close()

	result := make([]metadata.ConstraintSummary, 0)
	for rows.Next() {
		var item metadata.ConstraintSummary
		if err := rows.Scan(&item.Name, &item.Type, &item.Columns); err != nil {
			return nil, fmt.Errorf("scan constraint summary: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate constraint summaries: %w", err)
	}

	return result, nil
}

func (r *CatalogRepository) loadIndexes(ctx context.Context, schema string, table string) ([]metadata.IndexSummary, error) {
	queryCtx, cancel := WithQueryTimeout(ctx, r.timeout)
	defer cancel()

	rows, err := r.pool.Query(queryCtx, DescribeTableIndexesQuery, schema, table)
	if err != nil {
		return nil, fmt.Errorf("describe table indexes query: %w", err)
	}
	defer rows.Close()

	result := make([]metadata.IndexSummary, 0)
	for rows.Next() {
		var item metadata.IndexSummary
		if err := rows.Scan(&item.Name, &item.IsUnique, &item.Columns, &item.Predicate); err != nil {
			return nil, fmt.Errorf("scan index summary: %w", err)
		}
		result = append(result, item)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate index summaries: %w", err)
	}

	return result, nil
}
