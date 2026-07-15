package mcp

import (
	"context"

	"db-metadata-mcp/internal/metadata"
	"db-metadata-mcp/internal/registry"
)

type Handlers struct {
	registry *registry.DatabaseRegistry
}

func NewHandlers(registry *registry.DatabaseRegistry) Handlers {
	return Handlers{registry: registry}
}

func (h Handlers) ListRegisteredDatabases(ctx context.Context) (metadata.ListRegisteredDatabasesResponse, error) {
	return h.registry.ListRegistered(ctx)
}

func (h Handlers) ListMountedDatabases(ctx context.Context) (metadata.ListMountedDatabasesResponse, error) {
	return h.registry.ListMounted(ctx)
}

func (h Handlers) MountDatabase(ctx context.Context, request metadata.MountDatabaseRequest) (metadata.MountStatus, error) {
	status, err := h.registry.Mount(ctx, request.DBID)
	return metadata.MountStatus(status), err
}

func (h Handlers) UnmountDatabase(ctx context.Context, request metadata.UnmountDatabaseRequest) (metadata.MountStatus, error) {
	status, err := h.registry.Unmount(ctx, request.DBID)
	return metadata.MountStatus(status), err
}

func (h Handlers) ListSchemas(ctx context.Context, request metadata.ListSchemasRequest) ([]metadata.SchemaSummary, error) {
	mounted, err := h.registry.Repository(ctx, request.DBID)
	if err != nil {
		return nil, err
	}
	return mounted.Repository.ListSchemas(ctx)
}

func (h Handlers) ListTables(ctx context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	mounted, err := h.registry.Repository(ctx, request.DBID)
	if err != nil {
		return nil, err
	}
	return mounted.Repository.ListTables(ctx, request)
}

func (h Handlers) DescribeTable(ctx context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	mounted, err := h.registry.Repository(ctx, request.DBID)
	if err != nil {
		return metadata.TableDescription{}, err
	}
	return mounted.Repository.DescribeTable(ctx, request)
}

func (h Handlers) GetTableRelationships(ctx context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	mounted, err := h.registry.Repository(ctx, request.DBID)
	if err != nil {
		return nil, err
	}
	return mounted.Repository.GetTableRelationships(ctx, request)
}
