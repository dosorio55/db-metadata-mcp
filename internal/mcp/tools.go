package mcp

const (
	ToolListRegisteredDatabases = "list_registered_databases"
	ToolListMountedDatabases    = "list_mounted_databases"
	ToolMountDatabase           = "mount_database"
	ToolUnmountDatabase         = "unmount_database"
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
			Name:        ToolListRegisteredDatabases,
			Description: "Return visible registered databases as {databases: []metadata.DatabaseSummary}; never includes connection URLs.",
			InputSchema: "{}",
			OutputShape: "{databases: []metadata.DatabaseSummary}",
		},
		{
			Name:        ToolListMountedDatabases,
			Description: "Return mounted databases as {databases: []metadata.DatabaseSummary}; never includes connection URLs.",
			InputSchema: "{}",
			OutputShape: "{databases: []metadata.DatabaseSummary}",
		},
		{
			Name:        ToolMountDatabase,
			Description: "Mount an enabled supported database by db_id and return metadata.MountStatus.",
			InputSchema: "{db_id:string}",
			OutputShape: "metadata.MountStatus",
		},
		{
			Name:        ToolUnmountDatabase,
			Description: "Unmount a mounted database by db_id and return metadata.MountStatus.",
			InputSchema: "{db_id:string}",
			OutputShape: "metadata.MountStatus",
		},
		{
			Name:        ToolListSchemas,
			Description: "Return allowed non-system schemas for db_id as {schemas: []metadata.SchemaSummary}.",
			InputSchema: "{db_id:string}",
			OutputShape: "{schemas: []metadata.SchemaSummary}",
		},
		{
			Name:        ToolListTables,
			Description: "Return allowed tables for a schema as {tables: []metadata.TableSummary}.",
			InputSchema: "{db_id:string,schema:string}",
			OutputShape: "{tables: []metadata.TableSummary}",
		},
		{
			Name:        ToolDescribeTable,
			Description: "Return normalized table metadata as metadata.TableDescription.",
			InputSchema: "{db_id:string,schema:string,table:string}",
			OutputShape: "metadata.TableDescription",
		},
		{
			Name:        ToolGetTableRelationships,
			Description: "Return foreign-key relationships as {relationships: []metadata.TableRelationship}.",
			InputSchema: "{db_id:string,schema:string,table:string}",
			OutputShape: "{relationships: []metadata.TableRelationship}",
		},
	}
}
