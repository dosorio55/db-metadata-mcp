package mcp

import (
	"context"
	"strings"
	"testing"
	"time"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/metadata"
)

type stubRepository struct{}

func (stubRepository) ListSchemas(context.Context) ([]metadata.SchemaSummary, error) { return nil, nil }
func (stubRepository) ListTables(context.Context, metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	return nil, nil
}
func (stubRepository) DescribeTable(context.Context, metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	return metadata.TableDescription{}, nil
}
func (stubRepository) GetTableRelationships(context.Context, metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	return nil, nil
}

func TestNewServerEnforcesStartupBoundaryInputs(t *testing.T) {
	if _, err := NewServer("db-metadata-mcp", stubRepository{}); err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	if _, err := NewServer(" ", stubRepository{}); err == nil {
		t.Fatalf("NewServer() with blank name succeeded, want error")
	}
	if _, err := NewServer("db-metadata-mcp", nil); err == nil {
		t.Fatalf("NewServer() with nil repository succeeded, want error")
	}
}

func TestToolSpecsExposeOnlyMetadataTools(t *testing.T) {
	got := ToolSpecs()
	want := []string{ToolListSchemas, ToolListTables, ToolDescribeTable, ToolGetTableRelationships}

	if len(got) != len(want) {
		t.Fatalf("ToolSpecs() length = %d, want %d", len(got), len(want))
	}
	for i, spec := range got {
		if spec.Name != want[i] {
			t.Fatalf("ToolSpecs()[%d].Name = %q, want %q", i, spec.Name, want[i])
		}
		if spec.InputSchema == "" || spec.OutputShape == "" {
			t.Fatalf("ToolSpecs()[%d] missing contract shape: %#v", i, spec)
		}
	}
}

func TestToolSpecsDoNotExposeArbitrarySQLOrLegacyTools(t *testing.T) {
	for _, spec := range ToolSpecs() {
		name := strings.ToLower(spec.Name)
		contract := strings.ToLower(spec.Name + " " + spec.Description + " " + spec.InputSchema + " " + spec.OutputShape)

		if strings.Contains(name, "sql") || strings.Contains(name, "ddl") || strings.Contains(name, "query") || strings.Contains(name, "weather") {
			t.Fatalf("ToolSpecs() exposed forbidden tool name %q", spec.Name)
		}
		for _, forbiddenInput := range []string{"sql", "query", "statement", "ddl", "rows", "sample"} {
			if strings.Contains(contract, forbiddenInput+":") || strings.Contains(contract, forbiddenInput+" string") {
				t.Fatalf("ToolSpecs() exposed arbitrary-SQL-shaped input %q in %#v", forbiddenInput, spec)
			}
		}
	}
}

func TestHandlersReturnSafeErrorsForInvalidOrDisallowedInputs(t *testing.T) {
	allowlist, err := config.ParseSchemaAllowlist("public,app")
	if err != nil {
		t.Fatalf("ParseSchemaAllowlist() error = %v", err)
	}
	handlers := NewHandlers(db.NewCatalogRepository(nil, time.Second, allowlist))
	ctx := context.Background()

	tests := []struct {
		name string
		call func() error
		want string
	}{
		{name: "list tables rejects SQL-shaped schema", call: func() error {
			_, err := handlers.ListTables(ctx, metadata.ListTablesRequest{Schema: "public;select"})
			return err
		}, want: "invalid"},
		{name: "describe table rejects SQL-shaped table", call: func() error {
			_, err := handlers.DescribeTable(ctx, metadata.DescribeTableRequest{Schema: "app", Table: "orders;drop"})
			return err
		}, want: "invalid"},
		{name: "relationships reject disallowed schema", call: func() error {
			_, err := handlers.GetTableRelationships(ctx, metadata.GetTableRelationshipsRequest{Schema: "private", Table: "orders"})
			return err
		}, want: "not allowed"},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			err := tt.call()
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("handler error = %v, want safe %q rejection", err, tt.want)
			}
		})
	}
}
