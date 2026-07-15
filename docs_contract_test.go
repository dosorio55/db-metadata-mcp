package dbmetadatamcp_test

import (
	"os"
	"strings"
	"testing"
)

func TestDocsReflectMCPMetadataContract(t *testing.T) {
	readme := readText(t, "README.md")
	example := readText(t, "db-metadata-mcp.json.example")
	gitignore := readText(t, ".gitignore")

	for _, required := range []string{
		"No arbitrary SQL input",
		"No row data output",
		"System schemas stay excluded",
		"Schema/table inputs must be validated",
		"Metadata queries must use bounded timeouts",
		"MCP client config example",
		"db-metadata-mcp.json",
		"Database connection URLs are configuration-only",
	} {
		if !strings.Contains(readme, required) {
			t.Fatalf("README.md missing contract text %q", required)
		}
	}

	for _, tool := range []string{"list_databases", "list_schemas", "list_tables", "describe_table", "get_table_relationships"} {
		if !strings.Contains(readme, "`"+tool+"`") {
			t.Fatalf("README.md missing documented tool %q", tool)
		}
	}
	for _, forbiddenTool := range []string{"get_table_ddl", "execute_sql", "query_sql"} {
		if strings.Contains(strings.ToLower(readme), "`"+forbiddenTool+"`") {
			t.Fatalf("README.md documents forbidden/out-of-scope tool %q", forbiddenTool)
		}
	}
	if strings.Contains(strings.ToLower(readme), "todo") {
		t.Fatalf("README.md still contains TODO text instead of finalized run/setup docs")
	}

	for _, required := range []string{"serverName", "databases", "name", "url", "schemaAllowlist", "maxQueryTimeoutMs"} {
		if !strings.Contains(example, required) {
			t.Fatalf("db-metadata-mcp.json.example missing %q", required)
		}
	}
	if !strings.Contains(gitignore, "db-metadata-mcp.json") || !strings.Contains(gitignore, "!db-metadata-mcp.json.example") {
		t.Fatalf(".gitignore must ignore db-metadata-mcp.json while keeping db-metadata-mcp.json.example committed")
	}
}

func readText(t *testing.T, path string) string {
	t.Helper()
	contents, err := os.ReadFile(path)
	if err != nil {
		t.Fatalf("read %s: %v", path, err)
	}
	return string(contents)
}
