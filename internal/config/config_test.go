package config

import (
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"testing"
	"time"
)

func TestLoadFromFileRequiresOwnerOnlyPermissions(t *testing.T) {
	validJSON := `{
		"serverName": "test",
		"databases": [
			{
				"name": "demo",
				"url": "postgres://localhost/db",
				"schemaAllowlist": ["public"]
			}
		]
	}`

	tests := []struct {
		name string
		perm os.FileMode
	}{
		{name: "0644", perm: 0o644},
		{name: "0640", perm: 0o640},
		{name: "0660", perm: 0o660},
		{name: "0622", perm: 0o622},
	}
	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			path := writeFile(t, validJSON, tt.perm)

			_, err := LoadFromFile(path)
			if err == nil || !strings.Contains(err.Error(), "permissions must not allow group or other access") {
				t.Fatalf("LoadFromFile() error = %v, want permission error", err)
			}
		})
	}

	t.Run("0600", func(t *testing.T) {
		path := writeFile(t, validJSON, 0o600)

		cfg, err := LoadFromFile(path)
		if err != nil {
			t.Fatalf("LoadFromFile() error = %v", err)
		}
		if cfg.ServerName != "test" {
			t.Fatalf("ServerName = %q, want test", cfg.ServerName)
		}
	})
}

func TestLoadFromFileRejectsUnknownFields(t *testing.T) {
	path := writeFile(t, `{
		"serverName": "test",
		"unknownTopLevel": true,
		"databases": [
			{
				"name": "demo",
				"url": "postgres://localhost/db",
				"schemaAllowlist": ["public"],
				"unknownDbField": 1
			}
		]
	}`, 0o600)

	_, err := LoadFromFile(path)
	if err == nil || !strings.Contains(err.Error(), "unknown field") {
		t.Fatalf("LoadFromFile() error = %v, want unknown field error", err)
	}
}

func TestLoadFromFileRejectsInvalidJSON(t *testing.T) {
	for _, contents := range []string{
		`not json`,
		`{"serverName": "test", "databases": [`,
		`{"serverName": "test"}{"serverName": "test2"}`,
	} {
		t.Run(contents, func(t *testing.T) {
			path := writeFile(t, contents, 0o600)

			_, err := LoadFromFile(path)
			if err == nil || !strings.Contains(err.Error(), "parse") {
				t.Fatalf("LoadFromFile() error = %v, want parse error", err)
			}
		})
	}
}

func TestLoadFromFileRejectsNonRegularFile(t *testing.T) {
	dir := t.TempDir()

	_, err := LoadFromFile(dir)
	if err == nil || !strings.Contains(err.Error(), "regular file") {
		t.Fatalf("LoadFromFile() error = %v, want regular file error", err)
	}
}

func TestNormalizeFileConfigValid(t *testing.T) {
	cfg, err := NormalizeFileConfig(FileConfig{
		ServerName:        " demo-server ",
		LogLevel:          " debug ",
		MaxQueryTimeoutMS: 1500,
		Databases: []DatabaseFileConfig{
			{
				Name:            " demo ",
				Description:     " Demo DB ",
				URL:             " postgres://user:pass@localhost/db ",
				SchemaAllowlist: []string{" public ", "app"},
			},
			{
				Name:            "prod",
				URL:             "postgres://localhost/prod",
				SchemaAllowlist: []string{"*"},
			},
		},
	})
	if err != nil {
		t.Fatalf("NormalizeFileConfig() error = %v", err)
	}

	if cfg.ServerName != "demo-server" {
		t.Fatalf("ServerName = %q, want demo-server", cfg.ServerName)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q, want debug", cfg.LogLevel)
	}
	if cfg.MaxQueryTimeoutMS != 1500 {
		t.Fatalf("MaxQueryTimeoutMS = %d, want 1500", cfg.MaxQueryTimeoutMS)
	}
	if cfg.QueryTimeout != 1500*time.Millisecond {
		t.Fatalf("QueryTimeout = %v, want 1500ms", cfg.QueryTimeout)
	}
	if len(cfg.Databases) != 2 {
		t.Fatalf("Databases length = %d, want 2", len(cfg.Databases))
	}

	demo := cfg.Databases[0]
	if demo.Name != "demo" || demo.Description != "Demo DB" || demo.URL != "postgres://user:pass@localhost/db" {
		t.Fatalf("demo DatabaseConfig = %+v, want trimmed name/description/url", demo)
	}
	if !demo.SchemaAllowlist.Permits("public") || !demo.SchemaAllowlist.Permits("app") {
		t.Fatalf("demo allowlist did not permit configured schemas: %#v", demo.SchemaAllowlist)
	}
	if demo.SchemaAllowlist.IsWildcard() {
		t.Fatalf("demo allowlist unexpectedly wildcard")
	}

	prod := cfg.Databases[1]
	if prod.Name != "prod" {
		t.Fatalf("prod DatabaseConfig.Name = %q, want prod", prod.Name)
	}
	if !prod.SchemaAllowlist.IsWildcard() {
		t.Fatalf("prod allowlist was not wildcard")
	}
}

func TestNormalizeFileConfigDefaultsTimeout(t *testing.T) {
	cfg, err := NormalizeFileConfig(FileConfig{
		ServerName: "test",
		Databases: []DatabaseFileConfig{
			{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: []string{"public"}},
		},
	})
	if err != nil {
		t.Fatalf("NormalizeFileConfig() error = %v", err)
	}
	if cfg.MaxQueryTimeoutMS != DefaultMaxQueryTimeoutMS {
		t.Fatalf("MaxQueryTimeoutMS = %d, want default %d", cfg.MaxQueryTimeoutMS, DefaultMaxQueryTimeoutMS)
	}
}

func TestNormalizeFileConfigRejectsInvalidServerName(t *testing.T) {
	_, err := NormalizeFileConfig(FileConfig{
		ServerName: "",
		Databases:  []DatabaseFileConfig{{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: []string{"public"}}},
	})
	if err == nil || !strings.Contains(err.Error(), "serverName is required") {
		t.Fatalf("NormalizeFileConfig() error = %v, want serverName required error", err)
	}
}

func TestNormalizeFileConfigRejectsInvalidTimeout(t *testing.T) {
	for _, timeout := range []int{-1, -100} {
		t.Run("negative_"+strconv.Itoa(timeout), func(t *testing.T) {
			_, err := NormalizeFileConfig(FileConfig{
				ServerName:        "test",
				MaxQueryTimeoutMS: timeout,
				Databases:         []DatabaseFileConfig{{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: []string{"public"}}},
			})
			if err == nil || !strings.Contains(err.Error(), "maxQueryTimeoutMs must be greater than zero") {
				t.Fatalf("NormalizeFileConfig() error = %v, want timeout error", err)
			}
		})
	}

	t.Run("too large", func(t *testing.T) {
		_, err := NormalizeFileConfig(FileConfig{
			ServerName:        "test",
			MaxQueryTimeoutMS: int(^uint64(0) >> 1),
			Databases:         []DatabaseFileConfig{{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: []string{"public"}}},
		})
		if err == nil || !strings.Contains(err.Error(), "maxQueryTimeoutMs is too large") {
			t.Fatalf("NormalizeFileConfig() error = %v, want too large error", err)
		}
	})
}

func TestNormalizeFileConfigRejectsInvalidDatabases(t *testing.T) {
	base := func() FileConfig {
		return FileConfig{
			ServerName: "test",
			Databases:  []DatabaseFileConfig{{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: []string{"public"}}},
		}
	}

	tests := []struct {
		name string
		cfg  FileConfig
		want string
	}{
		{
			name: "no databases",
			cfg: FileConfig{
				ServerName: "test",
				Databases:  []DatabaseFileConfig{},
			},
			want: "databases must include at least one database",
		},
		{
			name: "invalid database name",
			cfg: FileConfig{
				ServerName: "test",
				Databases:  []DatabaseFileConfig{{Name: "1demo", URL: "postgres://localhost/db", SchemaAllowlist: []string{"public"}}},
			},
			want: "database name",
		},
		{
			name: "duplicate database name",
			cfg: FileConfig{
				ServerName: "test",
				Databases: []DatabaseFileConfig{
					{Name: "demo", URL: "postgres://localhost/db1", SchemaAllowlist: []string{"public"}},
					{Name: "demo", URL: "postgres://localhost/db2", SchemaAllowlist: []string{"app"}},
				},
			},
			want: "database name \"demo\" is duplicated",
		},
		{
			name: "missing database url",
			cfg: FileConfig{
				ServerName: "test",
				Databases:  []DatabaseFileConfig{{Name: "demo", URL: "", SchemaAllowlist: []string{"public"}}},
			},
			want: "database \"demo\" url is required",
		},
		{
			name: "empty schemaAllowlist",
			cfg: func() FileConfig {
				cfg := base()
				cfg.Databases[0].SchemaAllowlist = []string{}
				return cfg
			}(),
			want: "schemaAllowlist is required",
		},
		{
			name: "empty schema entry",
			cfg: func() FileConfig {
				cfg := base()
				cfg.Databases[0].SchemaAllowlist = []string{"public", ""}
				return cfg
			}(),
			want: "empty schema entry",
		},
		{
			name: "system schema",
			cfg: func() FileConfig {
				cfg := base()
				cfg.Databases[0].SchemaAllowlist = []string{"pg_catalog"}
				return cfg
			}(),
			want: "system schema",
		},
		{
			name: "invalid schema pattern",
			cfg: func() FileConfig {
				cfg := base()
				cfg.Databases[0].SchemaAllowlist = []string{"schema-name"}
				return cfg
			}(),
			want: "invalid schema name",
		},
		{
			name: "wildcard combined",
			cfg: func() FileConfig {
				cfg := base()
				cfg.Databases[0].SchemaAllowlist = []string{"*", "public"}
				return cfg
			}(),
			want: "wildcard cannot be combined",
		},
		{
			name: "duplicate schema entry",
			cfg: func() FileConfig {
				cfg := base()
				cfg.Databases[0].SchemaAllowlist = []string{"public", "public"}
				return cfg
			}(),
			want: "duplicate schema",
		},
	}

	for _, tt := range tests {
		t.Run(tt.name, func(t *testing.T) {
			_, err := NormalizeFileConfig(tt.cfg)
			if err == nil || !strings.Contains(err.Error(), tt.want) {
				t.Fatalf("NormalizeFileConfig() error = %v, want %q", err, tt.want)
			}
		})
	}
}

func TestConfigErrorsDoNotLeakSecrets(t *testing.T) {
	secretURL := "postgres://user:super-secret-password@localhost:5432/db"
	cfg := FileConfig{
		ServerName: "test",
		Databases: []DatabaseFileConfig{
			{
				Name:            "demo",
				URL:             secretURL,
				SchemaAllowlist: []string{"public", "public"},
			},
		},
	}

	_, err := NormalizeFileConfig(cfg)
	if err == nil {
		t.Fatalf("NormalizeFileConfig() succeeded, want error")
	}
	if strings.Contains(err.Error(), secretURL) {
		t.Fatalf("NormalizeFileConfig() leaked URL in error: %v", err)
	}
	if strings.Contains(err.Error(), "super-secret-password") {
		t.Fatalf("NormalizeFileConfig() leaked password in error: %v", err)
	}

	path := writeFile(t, `{
		"serverName": "test",
		"databases": [
			{
				"name": "demo",
				"url": "`+secretURL+`",
				"schemaAllowlist": ["public", "public"]
			}
		]
	}`, 0o600)

	_, err = LoadFromFile(path)
	if err == nil {
		t.Fatalf("LoadFromFile() succeeded, want error")
	}
	if strings.Contains(err.Error(), secretURL) {
		t.Fatalf("LoadFromFile() leaked URL in error: %v", err)
	}
	if strings.Contains(err.Error(), "super-secret-password") {
		t.Fatalf("LoadFromFile() leaked password in error: %v", err)
	}
}

func writeFile(t *testing.T, contents string, perm os.FileMode) string {
	t.Helper()
	path := filepath.Join(t.TempDir(), "db-metadata-mcp.json")
	if err := os.WriteFile(path, []byte(contents), perm); err != nil {
		t.Fatalf("write test config: %v", err)
	}
	// WriteFile applies the process umask, so set the exact mode under test.
	if err := os.Chmod(path, perm); err != nil {
		t.Fatalf("chmod test config: %v", err)
	}
	return path
}
