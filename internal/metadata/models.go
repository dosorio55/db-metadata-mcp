package metadata

import "time"

type DatabaseSummary struct {
	DBID           string   `json:"db_id"`
	Name           string   `json:"name"`
	Aliases        []string `json:"aliases,omitempty"`
	Description    string   `json:"description,omitempty"`
	Driver         string   `json:"driver"`
	Enabled        bool     `json:"enabled"`
	Hidden         bool     `json:"hidden"`
	MountOnStartup bool     `json:"mount_on_startup"`
	Mounted        bool     `json:"mounted"`
	LastError      string   `json:"last_error,omitempty"`
}

type MountStatus struct {
	DBID        string    `json:"db_id"`
	Mounted     bool      `json:"mounted"`
	LastError   string    `json:"last_error,omitempty"`
	LastChecked time.Time `json:"last_checked"`
}

type ListRegisteredDatabasesResponse struct {
	Databases []DatabaseSummary `json:"databases"`
}

type ListMountedDatabasesResponse struct {
	Databases []DatabaseSummary `json:"databases"`
}

type MountDatabaseRequest struct {
	DBID string `json:"db_id"`
}

type UnmountDatabaseRequest struct {
	DBID string `json:"db_id"`
}

type SchemaSummary struct {
	Name string `json:"name"`
}

type ListSchemasResponse struct {
	Schemas []SchemaSummary `json:"schemas"`
}

type ListSchemasRequest struct {
	DBID string `json:"db_id"`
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

type ListTablesRequest struct {
	DBID   string `json:"db_id"`
	Schema string `json:"schema"`
}

type DescribeTableRequest struct {
	DBID   string `json:"db_id"`
	Schema string `json:"schema"`
	Table  string `json:"table"`
}

type GetTableRelationshipsRequest struct {
	DBID   string `json:"db_id"`
	Schema string `json:"schema"`
	Table  string `json:"table"`
}
