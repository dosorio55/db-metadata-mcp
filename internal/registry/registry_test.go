package registry

import (
	"context"
	"errors"
	"strings"
	"testing"

	"db-metadata-mcp/internal/db"
	"db-metadata-mcp/internal/metadata"
	"db-metadata-mcp/internal/store"
)

func TestMountRecordsFailureForUnsupportedDriver(t *testing.T) {
	ctx := context.Background()
	registry := newTestRegistry(t,
		stubDatabaseStore{records: map[string]store.DatabaseRecord{
			"mysql-db": {ID: "mysql-db", Name: "Legacy", Driver: store.Driver("mysql"), Enabled: true},
		}},
		stubFactory{err: errors.New(`registered database "mysql-db" uses unsupported driver "mysql"`)},
	)

	status, err := registry.Mount(ctx, "mysql-db")
	if err == nil || !strings.Contains(err.Error(), `unsupported driver "mysql"`) {
		t.Fatalf("Mount() error = %v, want unsupported driver error", err)
	}
	if status.Mounted || !strings.Contains(status.LastError, `unsupported driver "mysql"`) {
		t.Fatalf("Mount() status = %#v, want failed status with driver error", status)
	}

	listed, err := registry.ListRegistered(ctx)
	if err != nil {
		t.Fatalf("ListRegistered() error = %v", err)
	}
	if len(listed.Databases) != 1 {
		t.Fatalf("ListRegistered() len = %d, want 1", len(listed.Databases))
	}
	if listed.Databases[0].Mounted || !strings.Contains(listed.Databases[0].LastError, `unsupported driver "mysql"`) {
		t.Fatalf("ListRegistered() summary = %#v", listed.Databases[0])
	}
	if strings.Contains(listed.Databases[0].Description, "postgres://") {
		t.Fatalf("ListRegistered() leaked connection details: %#v", listed.Databases[0])
	}
}

func TestMountStartupDatabasesIsBestEffortAndSkipsHiddenDisabledOrManualRecords(t *testing.T) {
	ctx := context.Background()
	factory := stubFactory{opened: make(map[string]int), mounted: map[string]MountedRepository{
		"good": {Repository: stubRepository{}, Close: func() {}},
	}, errs: map[string]error{
		"bad": errors.New("dial tcp timeout"),
	}}
	registry := newTestRegistry(t,
		stubDatabaseStore{records: map[string]store.DatabaseRecord{
			"good":   {ID: "good", Name: "Good", Driver: store.DriverPostgres, Enabled: true, MountOnStartup: true},
			"bad":    {ID: "bad", Name: "Bad", Driver: store.DriverPostgres, Enabled: true, MountOnStartup: true},
			"hidden": {ID: "hidden", Name: "Hidden", Driver: store.DriverPostgres, Enabled: true, Hidden: true, MountOnStartup: true},
			"off":    {ID: "off", Name: "Off", Driver: store.DriverPostgres, Enabled: false, MountOnStartup: true},
			"manual": {ID: "manual", Name: "Manual", Driver: store.DriverPostgres, Enabled: true, MountOnStartup: false},
		}},
		factory,
	)

	if err := registry.MountStartupDatabases(ctx); err != nil {
		t.Fatalf("MountStartupDatabases() error = %v, want nil best-effort mount", err)
	}

	if factory.opened["good"] != 1 || factory.opened["bad"] != 1 {
		t.Fatalf("factory opened counts = %#v, want startup attempts for good/bad only", factory.opened)
	}
	if factory.opened["hidden"] != 0 || factory.opened["off"] != 0 || factory.opened["manual"] != 0 {
		t.Fatalf("factory opened skipped counts = %#v, want hidden/off/manual skipped", factory.opened)
	}

	mounted, err := registry.ListMounted(ctx)
	if err != nil {
		t.Fatalf("ListMounted() error = %v", err)
	}
	if len(mounted.Databases) != 1 || mounted.Databases[0].DBID != "good" || !mounted.Databases[0].Mounted {
		t.Fatalf("ListMounted() = %#v, want only mounted good database", mounted.Databases)
	}

	registered, err := registry.ListRegistered(ctx)
	if err != nil {
		t.Fatalf("ListRegistered() error = %v", err)
	}
	byID := map[string]metadata.DatabaseSummary{}
	for _, item := range registered.Databases {
		byID[item.DBID] = item
	}
	if byID["bad"].Mounted || !strings.Contains(byID["bad"].LastError, "dial tcp timeout") {
		t.Fatalf("bad summary = %#v, want retained mount error", byID["bad"])
	}
	if _, ok := byID["hidden"]; ok {
		t.Fatalf("hidden database unexpectedly listed: %#v", byID["hidden"])
	}
}

func TestUnmountClosesMountedRepositoryAndUpdatesStatus(t *testing.T) {
	ctx := context.Background()
	closed := 0
	registry := newTestRegistry(t,
		stubDatabaseStore{records: map[string]store.DatabaseRecord{
			"analytics": {ID: "analytics", Name: "Analytics", Driver: store.DriverPostgres, Enabled: true},
		}},
		stubFactory{mounted: map[string]MountedRepository{
			"analytics": {Repository: stubRepository{}, Close: func() { closed++ }},
		}},
	)

	if _, err := registry.Mount(ctx, "analytics"); err != nil {
		t.Fatalf("Mount() error = %v", err)
	}

	status, err := registry.Unmount(ctx, "analytics")
	if err != nil {
		t.Fatalf("Unmount() error = %v", err)
	}
	if status.Mounted || status.LastError != "" {
		t.Fatalf("Unmount() status = %#v, want clean unmounted status", status)
	}
	if closed != 1 {
		t.Fatalf("mounted Close() calls = %d, want 1", closed)
	}

	mounted, err := registry.ListMounted(ctx)
	if err != nil {
		t.Fatalf("ListMounted() error = %v", err)
	}
	if len(mounted.Databases) != 0 {
		t.Fatalf("ListMounted() len = %d, want 0", len(mounted.Databases))
	}
}

func TestMountSanitizesConnectionURLsInReturnedErrorsAndStatus(t *testing.T) {
	ctx := context.Background()
	secretURL := "postgres://user:super-secret-password@db/analytics"
	otherURL := "postgres://debug:another-secret@db/other"
	registry := newTestRegistry(t,
		stubDatabaseStore{records: map[string]store.DatabaseRecord{
			"analytics": {ID: "analytics", Name: "Analytics", Driver: store.DriverPostgres, Enabled: true, ConnectionURL: secretURL},
		}},
		stubFactory{errs: map[string]error{
			"analytics": errors.New("dial failed for " + secretURL + " and " + otherURL),
		}},
	)

	status, err := registry.Mount(ctx, "analytics")
	if err == nil {
		t.Fatalf("Mount() succeeded, want sanitized open failure")
	}
	if !strings.Contains(err.Error(), "[REDACTED]") {
		t.Fatalf("Mount() error = %v, want redacted error", err)
	}
	if strings.Contains(err.Error(), secretURL) || strings.Contains(err.Error(), otherURL) || strings.Contains(err.Error(), "super-secret-password") || strings.Contains(err.Error(), "another-secret") {
		t.Fatalf("Mount() leaked connection string in error: %v", err)
	}
	if !strings.Contains(status.LastError, "[REDACTED]") {
		t.Fatalf("Mount() status = %#v, want redacted last_error", status)
	}
	if strings.Contains(status.LastError, secretURL) || strings.Contains(status.LastError, otherURL) || strings.Contains(status.LastError, "super-secret-password") || strings.Contains(status.LastError, "another-secret") {
		t.Fatalf("Mount() status leaked connection string: %#v", status)
	}

	listed, listErr := registry.ListRegistered(ctx)
	if listErr != nil {
		t.Fatalf("ListRegistered() error = %v", listErr)
	}
	if len(listed.Databases) != 1 {
		t.Fatalf("ListRegistered() len = %d, want 1", len(listed.Databases))
	}
	if strings.Contains(listed.Databases[0].LastError, secretURL) || strings.Contains(listed.Databases[0].LastError, otherURL) || strings.Contains(listed.Databases[0].LastError, "super-secret-password") || strings.Contains(listed.Databases[0].LastError, "another-secret") {
		t.Fatalf("ListRegistered() summary leaked connection string: %#v", listed.Databases[0])
	}
}

type stubDatabaseStore struct {
	records map[string]store.DatabaseRecord
	errList error
	errGet  error
}

func (s stubDatabaseStore) List(context.Context) ([]store.DatabaseRecord, error) {
	if s.errList != nil {
		return nil, s.errList
	}
	items := make([]store.DatabaseRecord, 0, len(s.records))
	for _, record := range s.records {
		items = append(items, record)
	}
	return items, nil
}

func (s stubDatabaseStore) Get(_ context.Context, dbID string) (store.DatabaseRecord, error) {
	if s.errGet != nil {
		return store.DatabaseRecord{}, s.errGet
	}
	record, ok := s.records[dbID]
	if !ok {
		return store.DatabaseRecord{}, errors.New("missing record")
	}
	return record, nil
}

func (s stubDatabaseStore) Close() error { return nil }

type stubFactory struct {
	mounted map[string]MountedRepository
	errs    map[string]error
	err     error
	opened  map[string]int
}

func (f stubFactory) Open(_ context.Context, record store.DatabaseRecord) (MountedRepository, error) {
	if f.opened != nil {
		f.opened[record.ID]++
	}
	if err, ok := f.errs[record.ID]; ok {
		return MountedRepository{}, err
	}
	if f.err != nil {
		return MountedRepository{}, f.err
	}
	if mounted, ok := f.mounted[record.ID]; ok {
		return mounted, nil
	}
	return MountedRepository{Repository: stubRepository{}, Close: func() {}}, nil
}

type stubRepository struct{}

func (stubRepository) ListSchemas(context.Context) ([]metadata.SchemaSummary, error) {
	return nil, nil
}

func (stubRepository) ListTables(context.Context, metadata.ListTablesRequest) ([]metadata.TableSummary, error) {
	return nil, nil
}

func (stubRepository) DescribeTable(context.Context, metadata.DescribeTableRequest) (metadata.TableDescription, error) {
	return metadata.TableDescription{}, nil
}

func (stubRepository) GetTableRelationships(context.Context, metadata.GetTableRelationshipsRequest) ([]metadata.TableRelationship, error) {
	return nil, nil
}

func newTestRegistry(t *testing.T, store stubDatabaseStore, factory stubFactory) *DatabaseRegistry {
	t.Helper()
	registry, err := NewDatabaseRegistry(store, factory)
	if err != nil {
		t.Fatalf("NewDatabaseRegistry() error = %v", err)
	}
	return registry
}

var _ db.MetadataRepository = stubRepository{}
