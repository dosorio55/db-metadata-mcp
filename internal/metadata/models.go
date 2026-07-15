package metadata

type DatabaseSummary struct {
	Name        string `json:"name"`
	Description string `json:"description,omitempty"`
}

type ListDatabasesResponse struct {
	Databases []DatabaseSummary `json:"databases"`
}

type SchemaSummary struct {
	Name string `json:"name"`
}

type ListSchemasResponse struct {
	Schemas []SchemaSummary `json:"schemas"`
}

type TableSummary struct {
	Schema string `json:"schema"`
	Name   string `json:"name"`
	Type   string `json:"type"`
}

type ListTablesResponse struct {
	Tables []TableSummary `json:"tables"`
}

type ColumnDescription struct {
	Name         string `json:"name"`
	DataType     string `json:"data_type"`
	IsNullable   bool   `json:"is_nullable"`
	DefaultValue string `json:"default_value,omitempty"`
	Ordinal      int    `json:"ordinal"`
}

type ConstraintSummary struct {
	Name    string   `json:"name"`
	Type    string   `json:"type"`
	Columns []string `json:"columns"`
}

type IndexSummary struct {
	Name      string   `json:"name"`
	IsUnique  bool     `json:"is_unique"`
	Columns   []string `json:"columns"`
	Predicate string   `json:"predicate,omitempty"`
}

type TableDescription struct {
	Schema      string              `json:"schema"`
	Name        string              `json:"name"`
	Columns     []ColumnDescription `json:"columns"`
	Constraints []ConstraintSummary `json:"constraints"`
	Indexes     []IndexSummary      `json:"indexes"`
}

type TableRelationship struct {
	ConstraintName string   `json:"constraint_name"`
	SourceSchema   string   `json:"source_schema"`
	SourceTable    string   `json:"source_table"`
	SourceColumns  []string `json:"source_columns"`
	TargetSchema   string   `json:"target_schema"`
	TargetTable    string   `json:"target_table"`
	TargetColumns  []string `json:"target_columns"`
}

type GetTableRelationshipsResponse struct {
	Relationships []TableRelationship `json:"relationships"`
}

type ListSchemasRequest struct {
	Database string `json:"database"`
}

type ListTablesRequest struct {
	Database string `json:"database"`
	Schema   string `json:"schema"`
}

type DescribeTableRequest struct {
	Database string `json:"database"`
	Schema   string `json:"schema"`
	Table    string `json:"table"`
}

type GetTableRelationshipsRequest struct {
	Database string `json:"database"`
	Schema   string `json:"schema"`
	Table    string `json:"table"`
}
