package mcp

import (
	"context"
	"fmt"
	"strings"

	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/metadata"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

type Server struct {
	name       string
	handlers   Handlers
	repository db.MultiDatabaseMetadataRepository
	server     *sdkmcp.Server
}

func NewServer(name string, repository db.MultiDatabaseMetadataRepository) (*Server, error) {
	if strings.TrimSpace(name) == "" {
		return nil, fmt.Errorf("server name is required")
	}
	if repository == nil {
		return nil, fmt.Errorf("metadata repository is required")
	}

	handlers := NewHandlers(repository)
	server := sdkmcp.NewServer(&sdkmcp.Implementation{Name: name}, nil)

	s := &Server{
		name:       name,
		handlers:   handlers,
		repository: repository,
		server:     server,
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

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolListDatabases,
		Description: "List configured databases by safe name and optional description. Database URLs are never returned.",
		Annotations: readonly,
	}, func(ctx context.Context, _ *sdkmcp.CallToolRequest, _ struct{}) (*sdkmcp.CallToolResult, any, error) {
		result, err := s.handlers.ListDatabases(ctx)
		return nil, metadata.ListDatabasesResponse{Databases: result}, err
	})

	sdkmcp.AddTool(s.server, &sdkmcp.Tool{
		Name:        ToolListSchemas,
		Description: "List allowed non-system schemas visible to the selected configured database user.",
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
