package mcp

import (
	"context"
	"fmt"
	"strings"

	"db-metadata-mcp/internal/metadata"
	"db-metadata-mcp/internal/registry"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	name     string
	handlers Handlers
	registry *registry.DatabaseRegistry
	server   *sdkmcp.Server
}

func NewServer(name string, registry *registry.DatabaseRegistry) (*Server, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("server name is required")
	}
	if registry == nil {
		return nil, fmt.Errorf("database registry is required")
	}

	handlers := NewHandlers(registry)
	server := sdkmcp.NewServer(&sdkmcp.Implementation{Name: name}, nil)

	s := &Server{
		name:     name,
		handlers: handlers,
		registry: registry,
		server:   server,
	}

	s.registerTools()

	return s, nil
}

func (s *Server) Run(ctx context.Context) error {
	return s.server.Run(ctx, &sdkmcp.StdioTransport{})
}

func (s *Server) registerTools() {
	readonly := &sdkmcp.ToolAnnotations{
		ReadOnlyHint:   true,
		IdempotentHint: true,
		OpenWorldHint:  boolPtr(false),
	}
	mutating := &sdkmcp.ToolAnnotations{
		ReadOnlyHint:   false,
		IdempotentHint: false,
		OpenWorldHint:  boolPtr(false),
	}

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolListRegisteredDatabases,
		Description: "List registered databases visible to MCP without connection URLs.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, _ struct{}) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.ListRegisteredDatabases(ctx)
		return nil, result, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolListMountedDatabases,
		Description: "List currently mounted databases without connection URLs.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, _ struct{}) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.ListMountedDatabases(ctx)
		return nil, result, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolMountDatabase,
		Description: "Mount an enabled supported database by db_id.",
		Annotations: mutating,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, input metadata.MountDatabaseRequest) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.MountDatabase(ctx, input)
		return nil, result, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolUnmountDatabase,
		Description: "Unmount a mounted database by db_id.",
		Annotations: mutating,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, input metadata.UnmountDatabaseRequest) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.UnmountDatabase(ctx, input)
		return nil, result, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolListSchemas,
		Description: "List allowed non-system schemas visible to the requested mounted database.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, input metadata.ListSchemasRequest) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.ListSchemas(ctx, input)
		return nil, metadata.ListSchemasResponse{Schemas: result}, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolListTables,
		Description: "List allowed tables and views for a validated schema.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, input metadata.ListTablesRequest) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.ListTables(ctx, input)
		return nil, metadata.ListTablesResponse{Tables: result}, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolDescribeTable,
		Description: "Describe validated table columns, constraints, and indexes.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, input metadata.DescribeTableRequest) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.DescribeTable(ctx, input)
		return nil, result, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolGetTableRelationships,
		Description: "List validated foreign-key relationships for a table.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, input metadata.GetTableRelationshipsRequest) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.GetTableRelationships(ctx, input)
		return nil, metadata.GetTableRelationshipsResponse{Relationships: result}, err
	})
}

func boolPtr(value bool) *bool {
	return &value
}
