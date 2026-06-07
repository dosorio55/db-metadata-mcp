package mcp

const (
	ToolListSchemas          = "list_schemas"
	ToolListTables           = "list_tables"
	ToolDescribeTable        = "describe_table"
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
			Name:        ToolListSchemas,
			Description: "Return allowed non-system schemas as []metadata.SchemaSummary.",
			InputSchema: "{}",
			OutputShape: "[]metadata.SchemaSummary",
		},
		{
			Name:        ToolListTables,
			Description: "Return allowed tables for a schema as []metadata.TableSummary.",
			InputSchema: "{schema:string}",
			OutputShape: "[]metadata.TableSummary",
		},
		{
			Name:        ToolDescribeTable,
			Description: "Return normalized table metadata as metadata.TableDescription.",
			InputSchema: "{schema:string,table:string}",
			OutputShape: "metadata.TableDescription",
		},
		{
			Name:        ToolGetTableRelationships,
			Description: "Return foreign-key relationships as []metadata.TableRelationship.",
			InputSchema: "{schema:string,table:string}",
			OutputShape: "[]metadata.TableRelationship",
		},
	}
}
