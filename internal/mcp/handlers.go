package mcp

import (
	"context"

	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/metadata"
)

type Handlers struct {
	repository db.MetadataRepository
}

func NewHandlers(repository db.MetadataRepository) Handlers {
	return Handlers{repository: repository}
}

func (h Handlers) ListSchemas(ctx context.Context) ([]metadata.SchemaSummary, error) {
	return h.repository.ListSchemas(ctx)
}

func (h Handlers) ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	return h.repository.ListTables(ctx, request)
}

func (h Handlers) DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	return h.repository.DescribeTable(ctx, request)
}

func (h Handlers) GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	return h.repository.GetTableRelationships(ctx, request)
}
