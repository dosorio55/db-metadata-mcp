package mcp

import (
	"context"
	"strings"
	"testing"

	"db-metadata-mcp/internal/metadata"
)

type stubRepository struct {
	listDatabasesCalled          bool
	listSchemasCalled            bool
	listSchemasRequest           metadata.ListSchemasRequest
	listTablesCalled             bool
	listTablesRequest            metadata.ListTablesRequest
	describeTableCalled          bool
	describeTableRequest         metadata.DescribeTableRequest
	getTableRelationshipsCalled  bool
	getTableRelationshipsRequest metadata.GetTableRelationshipsRequest
}

func (r *stubRepository) ListDatabases(context.Context) ([]metadata.DatabaseSummary, error) {
	r.listDatabasesCalled = true
	return []metadata.DatabaseSummary{{Name: "demo", Description: "Demo DB"}}, nil
}

func (r *stubRepository) ListSchemas(_ context.Context, request metadata.ListSchemasRequest) ([]metadata.SchemaSummary, error) {
	r.listSchemasCalled = true
	r.listSchemasRequest = request
	return nil, nil
}

func (r *stubRepository) ListTables(_ context.Context, request metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	r.listTablesCalled = true
	r.listTablesRequest = request
	return nil, nil
}

func (r *stubRepository) DescribeTable(_ context.Context, request metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	r.describeTableCalled = true
	r.describeTableRequest = request
	return metadata.TableDescription{}, nil
}

func (r *stubRepository) GetTableRelationships(_ context.Context, request metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	r.getTableRelationshipsCalled = true
	r.getTableRelationshipsRequest = request
	return nil, nil
}

func TestNewServerEnforcesStartupBoundaryInputs(t *testing.T) {
	if _, err := NewServer("db-metadata-mcp", &stubRepository{}); err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}

	if _, err := NewServer(" ", &stubRepository{}); err == nil {
		t.Fatalf("NewServer() with blank name succeeded, want error")
	}
	if _, err := NewServer("db-metadata-mcp", nil); err == nil {
		t.Fatalf("NewServer() with nil repository succeeded, want error")
	}
}

func TestToolSpecsExposeAllMetadataTools(t *testing.T) {
	got := ToolSpecs()
	want := []string{ToolListDatabases, ToolListSchemas, ToolListTables, ToolDescribeTable, ToolGetTableRelationships}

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

func TestToolSpecsRequireDatabaseInputForSchemaTableTools(t *testing.T) {
	requiredDatabase := map[string]bool{
		ToolListSchemas:           true,
		ToolListTables:            true,
		ToolDescribeTable:         true,
		ToolGetTableRelationships: true,
	}

	for _, spec := range ToolSpecs() {
		if requiredDatabase[spec.Name] && !strings.Contains(spec.InputSchema, "database") {
			t.Fatalf("ToolSpecs()[%s] input schema %q missing required database field", spec.Name, spec.InputSchema)
		}
	}
}

func TestToolSpecsDoNotExposeArbitrarySQL(t *testing.T) {
	for _, spec := range ToolSpecs() {
		name := strings.ToLower(spec.Name)
		contract := strings.ToLower(spec.Name + " " + spec.Description + " " + spec.InputSchema + " " + spec.OutputShape)

		if strings.Contains(name, "sql") || strings.Contains(name, "ddl") || strings.Contains(name, "query") {
			t.Fatalf("ToolSpecs() exposed forbidden tool name %q", spec.Name)
		}
		for _, forbiddenInput := range []string{"sql", "query", "statement", "ddl", "rows", "sample"} {
			if strings.Contains(contract, forbiddenInput+":") || strings.Contains(contract, forbiddenInput+" string") {
				t.Fatalf("ToolSpecs() exposed arbitrary-SQL-shaped input %q in %#v", forbiddenInput, spec)
			}
		}
	}
}

func TestHandlersPassRequestsToRepository(t *testing.T) {
	spy := &stubRepository{}
	handlers := NewHandlers(spy)
	ctx := context.Background()

	if _, err := handlers.ListDatabases(ctx); err != nil {
		t.Fatalf("ListDatabases() error = %v", err)
	}
	if !spy.listDatabasesCalled {
		t.Fatalf("ListDatabases() did not call repository")
	}

	if _, err := handlers.ListSchemas(ctx, metadata.ListSchemasRequest{Database: "demo"}); err != nil {
		t.Fatalf("ListSchemas() error = %v", err)
	}
	if !spy.listSchemasCalled || spy.listSchemasRequest.Database != "demo" {
		t.Fatalf("ListSchemas() request = %+v, want database=demo", spy.listSchemasRequest)
	}

	if _, err := handlers.ListTables(ctx, metadata.ListTablesRequest{Database: "demo", Schema: "app"}); err != nil {
		t.Fatalf("ListTables() error = %v", err)
	}
	if !spy.listTablesCalled || spy.listTablesRequest.Database != "demo" || spy.listTablesRequest.Schema != "app" {
		t.Fatalf("ListTables() request = %+v, want database=demo schema=app", spy.listTablesRequest)
	}

	if _, err := handlers.DescribeTable(ctx, metadata.DescribeTableRequest{Database: "demo", Schema: "app", Table: "orders"}); err != nil {
		t.Fatalf("DescribeTable() error = %v", err)
	}
	if !spy.describeTableCalled || spy.describeTableRequest.Database != "demo" {
		t.Fatalf("DescribeTable() request = %+v, want database=demo", spy.describeTableRequest)
	}

	if _, err := handlers.GetTableRelationships(ctx, metadata.GetTableRelationshipsRequest{Database: "demo", Schema: "app", Table: "orders"}); err != nil {
		t.Fatalf("GetTableRelationships() error = %v", err)
	}
	if !spy.getTableRelationshipsCalled || spy.getTableRelationshipsRequest.Database != "demo" {
		t.Fatalf("GetTableRelationships() request = %+v, want database=demo", spy.getTableRelationshipsRequest)
	}
}
