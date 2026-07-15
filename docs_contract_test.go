package dbmetadatamcp_test

import (
	"os"
	"strings"
	"testing"
)

func TestDocsReflectMCPMetadataContract(t *testing.T) {
	readme := readText(t, "README.md")
	envExample := readText(t, ".env-example")
	gitignore := readText(t, ".gitignore")

	for _, required := range []string{
		"No arbitrary SQL input",
		"No row data output",
		"System schemas stay excluded",
		"Schema/table inputs must be validated",
		"Metadata queries must use bounded timeouts",
		"Only schemas allowlisted per registered database are exposed.",
		"MCP-facing outputs never include connection strings.",
		"MCP client config example",
		"DB_MODEL_ACCESS_STORE",
		"Legacy `DB_URL` and `DB_SCHEMA_ALLOWLIST` startup configuration is deprecated",
		"Startup mounts are best effort.",
		"requires `db_id`",
		"DB_MAX_QUERY_TIMEOUT_MS",
	} {
		if !strings.Contains(readme, required) {
			t.Fatalf("README.md missing contract text %q", required)
		}
	}

	for _, tool := range []string{"list_schemas", "list_tables", "describe_table", "get_table_relationships"} {
		if !strings.Contains(readme, "`"+tool+"`") {
			t.Fatalf("README.md missing documented tool %q", tool)
		}
	}
	for _, forbiddenTool := range []string{"get_table_ddl", "execute_sql", "query_sql", "weather"} {
		if strings.Contains(strings.ToLower(readme), "`"+forbiddenTool+"`") {
			t.Fatalf("README.md documents forbidden/out-of-scope tool %q", forbiddenTool)
		}
	}
	if strings.Contains(strings.ToLower(readme), "todo") {
		t.Fatalf("README.md still contains TODO text instead of finalized run/setup docs")
	}

	for _, required := range []string{"DB_MODEL_ACCESS_STORE=", "MCP_SERVER_NAME=db-metadata-mcp", "DB_MAX_QUERY_TIMEOUT_MS=3000", "DB_DEFAULT_MAX_CONNS=4"} {
		if !strings.Contains(envExample, required) {
			t.Fatalf(".env-example missing %q", required)
		}
	}
	for _, forbidden := range []string{"DB_URL=", "DB_SCHEMA_ALLOWLIST="} {
		if strings.Contains(envExample, forbidden) {
			t.Fatalf(".env-example still documents legacy setting %q", forbidden)
		}
	}
	if !strings.Contains(gitignore, ".env") || !strings.Contains(gitignore, "!.env-example") {
		t.Fatalf(".gitignore must ignore .env while keeping .env-example committed")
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
