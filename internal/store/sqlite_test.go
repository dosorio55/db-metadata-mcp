package store

import (
	"context"
	"database/sql"
	"os"
	"path/filepath"
	"strings"
	"testing"

	_ "modernc.org/sqlite"
)

func TestSQLiteDatabaseStoreListAndGetLoadRegisteredRecords(t *testing.T) {
	ctx := context.Background()
	store := openTestSQLiteStore(t, ctx)
	defer func() {
		if err := store.Close(); err != nil {
			t.Fatalf("Close() error = %v", err)
		}
	}()

	seedRegisteredDatabase(t, store.path, map[string]any{
		"id":               "analytics",
		"name":             "Analytics",
		"aliases_json":     `["bi","warehouse"]`,
		"description":      "Read replica",
		"driver":           "postgres",
		"connection_url":   "postgres://user:secret@localhost/analytics",
		"schema_allowlist": "public, reporting",
		"enabled":          1,
		"hidden":           0,
		"mount_on_startup": 1,
		"max_conns":        7,
	})
	seedRegisteredDatabase(t, store.path, map[string]any{
		"id":               "hidden-db",
		"name":             "Hidden",
		"aliases_json":     `[]`,
		"description":      "",
		"driver":           "postgres",
		"connection_url":   "postgres://user:secret@localhost/hidden",
		"schema_allowlist": "public",
		"enabled":          0,
		"hidden":           1,
		"mount_on_startup": 0,
		"max_conns":        0,
	})

	records, err := store.List(ctx)
	if err != nil {
		t.Fatalf("List() error = %v", err)
	}
	if len(records) != 2 {
		t.Fatalf("List() len = %d, want 2", len(records))
	}

	got, err := store.Get(ctx, "analytics")
	if err != nil {
		t.Fatalf("Get() error = %v", err)
	}
	if got.ID != "analytics" || got.Name != "Analytics" || got.Driver != DriverPostgres {
		t.Fatalf("Get() core fields = %#v", got)
	}
	if len(got.Aliases) != 2 || got.Aliases[0] != "bi" || got.Aliases[1] != "warehouse" {
		t.Fatalf("Get() aliases = %#v, want [bi warehouse]", got.Aliases)
	}
	if !got.SchemaAllowlist.Permits("public") || !got.SchemaAllowlist.Permits("reporting") || got.SchemaAllowlist.Permits("private") {
		t.Fatalf("Get() allowlist = %#v, want public/reporting only", got.SchemaAllowlist)
	}
	if !got.Enabled || got.Hidden || !got.MountOnStartup || got.MaxConns != 7 {
		t.Fatalf("Get() flags/max conns = %#v", got)
	}
}

func TestOpenSQLiteDatabaseStoreRequiresExistingRegistryFile(t *testing.T) {
	ctx := context.Background()
	path := filepath.Join(t.TempDir(), "missing-registry.sqlite")

	_, err := OpenSQLiteDatabaseStore(ctx, path)
	if err == nil {
		t.Fatalf("OpenSQLiteDatabaseStore() succeeded, want missing-file error")
	}
	if !strings.Contains(err.Error(), "does not exist") {
		t.Fatalf("OpenSQLiteDatabaseStore() error = %v, want missing-file guidance", err)
	}
}

func openTestSQLiteStore(t *testing.T, ctx context.Context) *SQLiteDatabaseStore {
	t.Helper()
	path := filepath.Join(t.TempDir(), "registry.sqlite")
	createTestRegistrySQLiteFile(t, path)
	store, err := OpenSQLiteDatabaseStore(ctx, path)
	if err != nil {
		t.Fatalf("OpenSQLiteDatabaseStore() error = %v", err)
	}
	return store
}

func seedRegisteredDatabase(t *testing.T, path string, row map[string]any) {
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

func createTestRegistrySQLiteFile(t *testing.T, path string) {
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
