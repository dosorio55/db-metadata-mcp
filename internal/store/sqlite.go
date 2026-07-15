package store

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"net/url"
	"os"
	"strings"

	_ "modernc.org/sqlite"

	"db-metadata-mcp/internal/config"
)

type SQLiteDatabaseStore struct {
	path string
	db   *sql.DB
}

func OpenSQLiteDatabaseStore(ctx context.Context, path string) (*SQLiteDatabaseStore, error) {
	trimmedPath := strings.TrimSpace(path)
	if trimmedPath == "" {
		return nil, fmt.Errorf("sqlite database store path is required")
	}

	info, err := os.Stat(trimmedPath)
	if err != nil {
		if os.IsNotExist(err) {
			return nil, fmt.Errorf("sqlite database store %q does not exist", trimmedPath)
		}
		return nil, fmt.Errorf("stat sqlite database store %q: %w", trimmedPath, err)
	}
	if info.IsDir() {
		return nil, fmt.Errorf("sqlite database store %q is a directory", trimmedPath)
	}

	dsn := (&url.URL{Scheme: "file", Path: trimmedPath, RawQuery: "mode=ro"}).String()
	db, err := sql.Open("sqlite", dsn)
	if err != nil {
		return nil, fmt.Errorf("open sqlite database store: %w", err)
	}

	if err := db.PingContext(ctx); err != nil {
		db.Close()
		return nil, fmt.Errorf("ping sqlite database store: %w", err)
	}

	return &SQLiteDatabaseStore{path: trimmedPath, db: db}, nil
}

func (s *SQLiteDatabaseStore) List(ctx context.Context) ([]DatabaseRecord, error) {
	rows, err := s.db.QueryContext(ctx, `
		SELECT id, name, aliases_json, description, driver, connection_url, schema_allowlist, enabled, hidden, mount_on_startup, max_conns
		FROM registered_databases
		ORDER BY name, id
	`)
	if err != nil {
		return nil, fmt.Errorf("list registered databases: %w", err)
	}
	defer rows.Close()

	records := make([]DatabaseRecord, 0)
	for rows.Next() {
		record, err := scanDatabaseRecord(rows.Scan)
		if err != nil {
			return nil, err
		}
		records = append(records, record)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("iterate registered databases: %w", err)
	}

	return records, nil
}

func (s *SQLiteDatabaseStore) Get(ctx context.Context, dbID string) (DatabaseRecord, error) {
	record, err := scanDatabaseRecord(func(dest ...any) error {
		return s.db.QueryRowContext(ctx, `
			SELECT id, name, aliases_json, description, driver, connection_url, schema_allowlist, enabled, hidden, mount_on_startup, max_conns
			FROM registered_databases
			WHERE id = ?
		`, dbID).Scan(dest...)
	})
	if err != nil {
		if err == sql.ErrNoRows {
			return DatabaseRecord{}, fmt.Errorf("registered database %q was not found", dbID)
		}
		return DatabaseRecord{}, fmt.Errorf("get registered database %q: %w", dbID, err)
	}

	return record, nil
}

func (s *SQLiteDatabaseStore) Close() error {
	if s == nil || s.db == nil {
		return nil
	}

	return s.db.Close()
}

func scanDatabaseRecord(scan func(dest ...any) error) (DatabaseRecord, error) {
	var (
		record          DatabaseRecord
		aliasesJSON     string
		schemaAllowlist string
	)

	if err := scan(
		&record.ID,
		&record.Name,
		&aliasesJSON,
		&record.Description,
		&record.Driver,
		&record.ConnectionURL,
		&schemaAllowlist,
		&record.Enabled,
		&record.Hidden,
		&record.MountOnStartup,
		&record.MaxConns,
	); err != nil {
		return DatabaseRecord{}, err
	}

	if err := json.Unmarshal([]byte(aliasesJSON), &record.Aliases); err != nil {
		return DatabaseRecord{}, fmt.Errorf("decode database aliases for %q: %w", record.ID, err)
	}

	allowlist, err := config.ParseSchemaAllowlist(schemaAllowlist)
	if err != nil {
		return DatabaseRecord{}, fmt.Errorf("parse schema allowlist for %q: %w", record.ID, err)
	}
	record.SchemaAllowlist = allowlist

	return record, nil
}
