package mcp

import (
	"context"
	"database/sql"
	"errors"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"testing"

	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/metadata"
	"db-metadata-mcp/internal/registry"
	"db-metadata-mcp/internal/store"

	sdkmcp "github.com/modelcontextprotocol/go-sdk/mcp"
)

func TestNewServerValidatesRequiredInputs(t *testing.T) {
	reg := newTestRegistry(t, testStore{}, testFactory{})

	if _, err := NewServer("db-metadata-mcp", reg); err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	if _, err := NewServer(" ", reg); err == nil {
		t.Fatalf("NewServer() with blank name succeeded, want error")
	}
	if _, err := NewServer("db-metadata-mcp", nil); err == nil {
		t.Fatalf("NewServer() with nil registry succeeded, want error")
	}
}

func TestToolSpecsAdvertiseRegistryToolsAndDBScopedMetadata(t *testing.T) {
	got := ToolSpecs()
	if len(got) != 8 {
		t.Fatalf("ToolSpecs() length = %d, want 8", len(got))
	}

	byName := map[string]ToolSpec{}
	for _, spec := range got {
		byName[spec.Name] = spec
		if strings.Contains(spec.Description, "postgres://") || strings.Contains(spec.OutputShape, "ConnectionURL") {
			t.Fatalf("ToolSpecs() leaked connection data in %#v", spec)
		}
	}

	for _, name := range []string{
		ToolListRegisteredDatabases,
		ToolListMountedDatabases,
		ToolMountDatabase,
		ToolUnmountDatabase,
		ToolListSchemas,
		ToolListTables,
		ToolDescribeTable,
		ToolGetTableRelationships,
	} {
		if _, ok := byName[name]; !ok {
			t.Fatalf("ToolSpecs() missing %q", name)
		}
	}

	for _, name := range []string{ToolListSchemas, ToolListTables, ToolDescribeTable, ToolGetTableRelationships} {
		if !strings.Contains(byName[name].InputSchema, "db_id:string") {
			t.Fatalf("ToolSpecs()[%q].InputSchema = %q, want db_id", name, byName[name].InputSchema)
		}
	}
}

func TestServerRegistersRegistryAndMetadataTools(t *testing.T) {
	ctx := context.Background()
	server := newTestServer(t, testStore{}, testFactory{})
	client := connectTestClient(t, ctx, server)

	tools, err := client.ListTools(ctx, nil)
	if err != nil {
		t.Fatalf("ListTools() error = %v", err)
	}

	got := make([]string, 0, len(tools.Tools))
	for _, tool := range tools.Tools {
		got = append(got, tool.Name)
	}
	slices.Sort(got)

	want := []string{
		ToolDescribeTable,
		ToolGetTableRelationships,
		ToolListMountedDatabases,
		ToolListRegisteredDatabases,
		ToolListSchemas,
		ToolListTables,
		ToolMountDatabase,
		ToolUnmountDatabase,
	}
	slices.Sort(want)

	if !slices.Equal(got, want) {
		t.Fatalf("ListTools() names = %#v, want %#v", got, want)
	}
}

func TestHandlersRouteMetadataByDBID(t *testing.T) {
	ctx := context.Background()
	reg := newTestRegistry(t, testStore{records: map[string]store.DatabaseRecord{
		"analytics": {ID: "analytics", Driver: store.DriverPostgres, Enabled: true},
		"app":       {ID: "app", Driver: store.DriverPostgres, Enabled: true},
	}}, testFactory{mounted: map[string]registry.MountedRepository{
		"analytics": {Repository: metadataRepo{schemas: []metadata.SchemaSummary{{Name: "warehouse"}}}, Close: func() {}},
		"app":       {Repository: metadataRepo{schemas: []metadata.SchemaSummary{{Name: "public"}}}, Close: func() {}},
	}})
	handlers := NewHandlers(reg)

	if _, err := reg.Mount(ctx, "analytics"); err != nil {
		t.Fatalf("Mount(analytics) error = %v", err)
	}
	if _, err := reg.Mount(ctx, "app"); err != nil {
		t.Fatalf("Mount(app) error = %v", err)
	}

	analytics, err := handlers.ListSchemas(ctx, metadata.ListSchemasRequest{DBID: "analytics"})
	if err != nil {
		t.Fatalf("ListSchemas(analytics) error = %v", err)
	}
	app, err := handlers.ListSchemas(ctx, metadata.ListSchemasRequest{DBID: "app"})
	if err != nil {
		t.Fatalf("ListSchemas(app) error = %v", err)
	}

	if len(analytics) != 1 || analytics[0].Name != "warehouse" {
		t.Fatalf("ListSchemas(analytics) = %#v, want warehouse route", analytics)
	}
	if len(app) != 1 || app[0].Name != "public" {
		t.Fatalf("ListSchemas(app) = %#v, want public route", app)
	}
}

func TestHandlersReturnClearErrorsForNotMountedAndUnsupportedDBs(t *testing.T) {
	ctx := context.Background()
	reg := newTestRegistry(t, testStore{records: map[string]store.DatabaseRecord{
		"postgres-db": {ID: "postgres-db", Driver: store.DriverPostgres, Enabled: true},
		"mysql-db":    {ID: "mysql-db", Driver: store.Driver("mysql"), Enabled: true},
	}}, testFactory{})
	handlers := NewHandlers(reg)

	_, err := handlers.ListSchemas(ctx, metadata.ListSchemasRequest{DBID: "postgres-db"})
	if err == nil || !strings.Contains(err.Error(), `call "mount_database" first`) {
		t.Fatalf("ListSchemas(postgres-db) error = %v, want not-mounted guidance", err)
	}

	_, err = handlers.ListSchemas(ctx, metadata.ListSchemasRequest{DBID: "mysql-db"})
	if err == nil || !strings.Contains(err.Error(), `unsupported driver "mysql"`) {
		t.Fatalf("ListSchemas(mysql-db) error = %v, want unsupported driver", err)
	}
}

func TestHandlersListVisibilityAndResponsesNeverLeakConnectionURLs(t *testing.T) {
	ctx := context.Background()
	reg := newTestRegistry(t, testStore{records: map[string]store.DatabaseRecord{
		"analytics": {
			ID:            "analytics",
			Name:          "Analytics",
			Driver:        store.DriverPostgres,
			Enabled:       true,
			ConnectionURL: "postgres://user:secret@db/analytics",
		},
		"hidden": {
			ID:            "hidden",
			Name:          "Hidden",
			Driver:        store.DriverPostgres,
			Enabled:       true,
			Hidden:        true,
			ConnectionURL: "postgres://user:secret@db/hidden",
		},
	}}, testFactory{mounted: map[string]registry.MountedRepository{
		"analytics": {Repository: metadataRepo{}, Close: func() {}},
	}})
	handlers := NewHandlers(reg)

	if _, err := reg.Mount(ctx, "analytics"); err != nil {
		t.Fatalf("Mount() error = %v", err)
	}

	registered, err := handlers.ListRegisteredDatabases(ctx)
	if err != nil {
		t.Fatalf("ListRegisteredDatabases() error = %v", err)
	}
	mounted, err := handlers.ListMountedDatabases(ctx)
	if err != nil {
		t.Fatalf("ListMountedDatabases() error = %v", err)
	}

	if len(registered.Databases) != 1 || registered.Databases[0].DBID != "analytics" {
		t.Fatalf("ListRegisteredDatabases() = %#v, want visible analytics only", registered.Databases)
	}
	if len(mounted.Databases) != 1 || mounted.Databases[0].DBID != "analytics" {
		t.Fatalf("ListMountedDatabases() = %#v, want mounted analytics only", mounted.Databases)
	}
	for _, summary := range append(registered.Databases, mounted.Databases...) {
		if strings.Contains(summary.Name, "postgres://") || strings.Contains(summary.Description, "postgres://") || strings.Contains(summary.LastError, "postgres://") {
			t.Fatalf("database summary leaked connection string: %#v", summary)
		}
	}
}

func TestMountStartupDatabasesMakesMetadataToolsAvailableForStartupMountedDBs(t *testing.T) {
	ctx := context.Background()
	path, sqliteStore := openSQLiteRegistryStore(t, ctx)
	defer func() {
		if err := sqliteStore.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	seedRegistryRow(t, path, map[string]any{
		"id":               "analytics",
		"name":             "Analytics",
		"aliases_json":     `[]`,
		"description":      "Warehouse",
		"driver":           "postgres",
		"connection_url":   "postgres://user:secret@localhost/analytics",
		"schema_allowlist": "warehouse",
		"enabled":          1,
		"hidden":           0,
		"mount_on_startup": 1,
		"max_conns":        4,
	})
	seedRegistryRow(t, path, map[string]any{
		"id":               "manual",
		"name":             "Manual",
		"aliases_json":     `[]`,
		"description":      "Manual only",
		"driver":           "postgres",
		"connection_url":   "postgres://user:secret@localhost/manual",
		"schema_allowlist": "public",
		"enabled":          1,
		"hidden":           0,
		"mount_on_startup": 0,
		"max_conns":        4,
	})

	reg, err := registry.NewDatabaseRegistry(sqliteStore, testFactory{mounted: map[string]registry.MountedRepository{
		"analytics": {Repository: metadataRepo{schemas: []metadata.SchemaSummary{{Name: "warehouse"}}}, Close: func() {}},
		"manual":    {Repository: metadataRepo{schemas: []metadata.SchemaSummary{{Name: "public"}}}, Close: func() {}},
	}})
	if err != nil {
		t.Fatalf("NewDatabaseRegistry() error = %v", err)
	}
	defer reg.Close()

	if err := reg.MountStartupDatabases(ctx); err != nil {
		t.Fatalf("MountStartupDatabases() error = %v", err)
	}

	handlers := NewHandlers(reg)
	startupSchemas, err := handlers.ListSchemas(ctx, metadata.ListSchemasRequest{DBID: "analytics"})
	if err != nil {
		t.Fatalf("ListSchemas(analytics) error = %v", err)
	}
	if len(startupSchemas) != 1 || startupSchemas[0].Name != "warehouse" {
		t.Fatalf("ListSchemas(analytics) = %#v, want startup-mounted warehouse schema", startupSchemas)
	}

	_, err = handlers.ListSchemas(ctx, metadata.ListSchemasRequest{DBID: "manual"})
	if err == nil || !strings.Contains(err.Error(), `call "mount_database" first`) {
		t.Fatalf("ListSchemas(manual) error = %v, want manual-mount guidance", err)
	}
}

func TestHandlersMountDatabaseSanitizesMountErrorsAndStatus(t *testing.T) {
	ctx := context.Background()
	secretURL := "postgres://user:super-secret-password@db/analytics"
	otherURL := "postgres://debug:another-secret@db/other"
	server := newTestServer(t, testStore{records: map[string]store.DatabaseRecord{
		"analytics": {ID: "analytics", Driver: store.DriverPostgres, Enabled: true, ConnectionURL: secretURL},
	}}, testFactory{errByID: map[string]error{
		"analytics": errors.New("connect failed for " + secretURL + " via " + otherURL),
	}})

	_, err := server.handlers.MountDatabase(ctx, metadata.MountDatabaseRequest{DBID: "analytics"})
	if err == nil {
		t.Fatalf("MountDatabase() succeeded, want sanitized mount failure")
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("MountDatabase() error = %v, want redacted error", err)
	}
	if strings.Contains(err.Error(), secretURL) || strings.Contains(err.Error(), otherURL) || strings.Contains(err.Error(), "super-secret-password") || strings.Contains(err.Error(), "another-secret") {
		t.Fatalf("MountDatabase() leaked connection string in error: %v", err)
	}
	registered, listErr := server.handlers.ListRegisteredDatabases(ctx)
	if listErr != nil {
		t.Fatalf("ListRegisteredDatabases() error = %v", listErr)
	}
	if len(registered.Databases) != 1 {
		t.Fatalf("ListRegisteredDatabases() len = %d, want 1", len(registered.Databases))
	}
	if !strings.Contains(registered.Databases[0].LastError, "[REDACTED]") {
		t.Fatalf("registered status = %#v, want redacted last_error", registered.Databases[0])
	}
	if strings.Contains(registered.Databases[0].LastError, secretURL) || strings.Contains(registered.Databases[0].LastError, otherURL) || strings.Contains(registered.Databases[0].LastError, "super-secret-password") || strings.Contains(registered.Databases[0].LastError, "another-secret") {
		t.Fatalf("registered status leaked connection string: %#v", registered.Databases[0])
	}
}

type testStore struct {
	records map[string]store.DatabaseRecord
	errList error
	errGet  error
}

func (s testStore) List(context.Context) ([]store.DatabaseRecord, error) {
	if s.errList != nil {
		return nil, s.errList
	}
	items := make([]store.DatabaseRecord, 0, len(s.records))
	for _, record := range s.records {
		items = append(items, record)
	}
	return items, nil
}

func (s testStore) Get(_ context.Context, dbID string) (store.DatabaseRecord, error) {
	if s.errGet != nil {
		return store.DatabaseRecord{}, s.errGet
	}
	record, ok := s.records[dbID]
	if !ok {
		return store.DatabaseRecord{}, errors.New("missing record")
	}
	return record, nil
}

func (testStore) Close() error { return nil }

type testFactory struct {
	mounted map[string]registry.MountedRepository
	err     error
	errByID map[string]error
}

func (f testFactory) Open(_ context.Context, record store.DatabaseRecord) (registry.MountedRepository, error) {
	if err, ok := f.errByID[record.ID]; ok {
		return registry.MountedRepository{}, err
	}
	if f.err != nil {
		return registry.MountedRepository{}, f.err
	}
	if mounted, ok := f.mounted[record.ID]; ok {
		return mounted, nil
	}
	return registry.MountedRepository{Repository: metadataRepo{}, Close: func() {}}, nil
}

type metadataRepo struct {
	schemas []metadata.SchemaSummary
}

func openSQLiteRegistryStore(t *testing.T, ctx context.Context) (string, *store.SQLiteDatabaseStore) {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry.sqlite")
	createSQLiteRegistryFile(t, path)
	sqliteStore, err := store.OpenSQLiteDatabaseStore(ctx, path)
	if err != nil {
		t.Fatalf("OpenSQLiteDatabaseStore() error = %v", err)
	}
	return path, sqliteStore
}

func createSQLiteRegistryFile(t *testing.T, path string) {
	t.Helper()
	file, err := os.Create(path)
	if err != nil {
		t.Fatalf("os.Create() error = %v", err)
	}
	if err := file.Close(); err != nil {
		t.Fatalf("file.Close() error = %v", err)
	}

	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		CREATE TABLE registered_databases (
			id TEXT PRIMARY KEY,
			name TEXT NOT NULL,
			aliases_json TEXT NOT NULL,
			description TEXT NOT NULL,
			driver TEXT NOT NULL,
			connection_url TEXT NOT NULL,
			schema_allowlist TEXT NOT NULL,
			enabled INTEGER NOT NULL,
			hidden INTEGER NOT NULL,
			mount_on_startup INTEGER NOT NULL,
			max_conns INTEGER NOT NULL
		)
	`)
	if err != nil {
		t.Fatalf("create registered_databases table error = %v", err)
	}
}

func seedRegistryRow(t *testing.T, path string, row map[string]any) {
	t.Helper()
	db, err := sql.Open("sqlite", path)
	if err != nil {
		t.Fatalf("sql.Open() error = %v", err)
	}
	defer db.Close()

	_, err = db.Exec(`
		INSERT INTO registered_databases (
			id, name, aliases_json, description, driver, connection_url, schema_allowlist, enabled, hidden, mount_on_startup, max_conns
		) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?)
	`,
		row["id"],
		row["name"],
		row["aliases_json"],
		row["description"],
		row["driver"],
		row["connection_url"],
		row["schema_allowlist"],
		row["enabled"],
		row["hidden"],
		row["mount_on_startup"],
		row["max_conns"],
	)
	if err != nil {
		t.Fatalf("seed insert error = %v", err)
	}
}

func (r metadataRepo) ListSchemas(context.Context) ([]metadata.SchemaSummary, error) {
	return r.schemas, nil
}

func (metadataRepo) ListTables(context.Context, metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	return nil, nil
}

func (metadataRepo) DescribeTable(context.Context, metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	return metadata.TableDescription{}, nil
}

func (metadataRepo) GetTableRelationships(context.Context, metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	return nil, nil
}

func newTestRegistry(t *testing.T, dbStore testStore, factory testFactory) *registry.DatabaseRegistry {
	t.Helper()
	reg, err := registry.NewDatabaseRegistry(dbStore, factory)
	if err != nil {
		t.Fatalf("NewDatabaseRegistry() error = %v", err)
	}
	return reg
}

func newTestServer(t *testing.T, dbStore testStore, factory testFactory) *Server {
	t.Helper()
	server, err := NewServer("db-metadata-mcp", newTestRegistry(t, dbStore, factory))
	if err != nil {
		t.Fatalf("NewServer() error = %v", err)
	}
	return server
}

func connectTestClient(t *testing.T, ctx context.Context, server *Server) *sdkmcp.ClientSession {
	t.Helper()
	client := sdkmcp.NewClient(&sdkmcp.Implementation{Name: "test-client"}, nil)
	serverTransport, clientTransport := sdkmcp.NewInMemoryTransports()
	serverSession, err := server.server.Connect(ctx, serverTransport, nil)
	if err != nil {
		t.Fatalf("server Connect() error = %v", err)
	}
	t.Cleanup(func() { _ = serverSession.Close() })

	clientSession, err := client.Connect(ctx, clientTransport, nil)
	if err != nil {
		t.Fatalf("client Connect() error = %v", err)
	}
	t.Cleanup(func() { _ = clientSession.Close() })

	return clientSession
}

var _ db.MetadataRepository = metadataRepo{}
