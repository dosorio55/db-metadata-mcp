package mcp

const (
	ToolListDatabases         = "list_databases"
	ToolListSchemas           = "list_schemas"
	ToolListTables            = "list_tables"
	ToolDescribeTable         = "describe_table"
	ToolGetTableRelationships = "get_table_relationships"
)

type ToolSpec struct {
	Name        string
	Description string
	InputSchema string
	OutputShape string
}

func ToolSpecs() []ToolSpec {
	return []ToolSpec{
		{
			Name:        ToolListDatabases,
			Description: "Return configured databases as {databases: []metadata.DatabaseSummary}; URLs are never exposed.",
			InputSchema: "{}",
			OutputShape: "{databases: []metadata.DatabaseSummary}",
		},
		{
			Name:        ToolListSchemas,
			Description: "Return allowed non-system schemas for a database as {schemas: []metadata.SchemaSummary}.",
			InputSchema: "{database:string}",
			OutputShape: "{schemas: []metadata.SchemaSummary}",
		},
		{
			Name:        ToolListTables,
			Description: "Return allowed tables for a schema as {tables: []metadata.TableSummary}.",
			InputSchema: "{database:string,schema:string}",
			OutputShape: "{tables: []metadata.TableSummary}",
		},
		{
			Name:        ToolDescribeTable,
			Description: "Return normalized table metadata as metadata.TableDescription.",
			InputSchema: "{database:string,schema:string,table:string}",
			OutputShape: "metadata.TableDescription",
		},
		{
			Name:        ToolGetTableRelationships,
			Description: "Return foreign-key relationships as {relationships: []metadata.TableRelationship}.",
			InputSchema: "{database:string,schema:string,table:string}",
			OutputShape: "{relationships: []metadata.TableRelationship}",
		},
	}
}
