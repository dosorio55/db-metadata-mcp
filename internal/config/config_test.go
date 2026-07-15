package config

import (
	"strings"
	"testing"
	"time"
)

func TestLoadFromEnvParsesStoreDrivenConfigAndDefaults(t *testing.T) {
	t.Setenv(EnvStorePath, " /tmp/registry.sqlite ")
	t.Setenv(EnvServerName, "")
	t.Setenv(EnvMaxQueryTimeoutMS, "")
	t.Setenv(EnvDefaultMaxConns, "")
	t.Setenv(EnvLogLevel, " debug ")
	t.Setenv("DB_URL", "postgres://legacy:secret@localhost/db")
	t.Setenv("DB_SCHEMA_ALLOWLIST", "public")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.StorePath != "/tmp/registry.sqlite" {
		t.Fatalf("StorePath = %q, want trimmed path", cfg.StorePath)
	}
	if cfg.ServerName != DefaultServerName {
		t.Fatalf("ServerName = %q, want %q", cfg.ServerName, DefaultServerName)
	}
	if cfg.QueryTimeout != time.Duration(DefaultMaxQueryTimeoutMS)*time.Millisecond {
		t.Fatalf("QueryTimeout = %v, want %dms", cfg.QueryTimeout, DefaultMaxQueryTimeoutMS)
	}
	if cfg.DefaultMaxConns != DefaultMaxConns {
		t.Fatalf("DefaultMaxConns = %d, want %d", cfg.DefaultMaxConns, DefaultMaxConns)
	}
	if cfg.LogLevel != "debug" {
		t.Fatalf("LogLevel = %q, want debug", cfg.LogLevel)
	}
}

func TestLoadFromEnvRequiresStorePath(t *testing.T) {
	t.Setenv(EnvStorePath, "")

	_, err := LoadFromEnv()
	if err == nil || !strings.Contains(err.Error(), EnvStorePath) {
		t.Fatalf("LoadFromEnv() error = %v, want %s required error", err, EnvStorePath)
	}
}

func TestLoadFromEnvParsesExplicitTimeoutServerNameAndDefaultMaxConns(t *testing.T) {
	t.Setenv(EnvStorePath, "/tmp/registry.sqlite")
	t.Setenv(EnvServerName, "metadata-dev")
	t.Setenv(EnvMaxQueryTimeoutMS, "1250")
	t.Setenv(EnvDefaultMaxConns, "9")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.ServerName != "metadata-dev" {
		t.Fatalf("ServerName = %q, want metadata-dev", cfg.ServerName)
	}
	if cfg.QueryTimeout != 1250*time.Millisecond {
		t.Fatalf("QueryTimeout = %v, want 1250ms", cfg.QueryTimeout)
	}
	if cfg.DefaultMaxConns != 9 {
		t.Fatalf("DefaultMaxConns = %d, want 9", cfg.DefaultMaxConns)
	}
}

func TestLoadFromEnvRejectsInvalidDefaultMaxConns(t *testing.T) {
	t.Setenv(EnvStorePath, "/tmp/registry.sqlite")
	t.Setenv(EnvDefaultMaxConns, "0")

	_, err := LoadFromEnv()
	if err == nil || !strings.Contains(err.Error(), EnvDefaultMaxConns) {
		t.Fatalf("LoadFromEnv() error = %v, want %s validation error", err, EnvDefaultMaxConns)
	}
}

func TestParseSchemaAllowlistWildcardPermitsOnlyNonSystemSchemas(t *testing.T) {
	allowlist, err := ParseSchemaAllowlist(" * ")
	if err != nil {
		t.Fatalf("ParseSchemaAllowlist() error = %v", err)
	}

	if !allowlist.IsWildcard() || !allowlist.Permits("public") {
		t.Fatalf("wildcard allowlist did not permit non-system schema: %#v", allowlist)
	}
	for _, schema := range []string{"", "pg_catalog", "information_schema", "pg_temp_1"} {
		if allowlist.Permits(schema) {
			t.Fatalf("wildcard allowlist permitted system/empty schema %q", schema)
		}
	}
}

func TestParseSchemaAllowlistTrimsAndDeduplicatesNamedSchemas(t *testing.T) {
	allowlist, err := ParseSchemaAllowlist(" public, app,public ")
	if err != nil {
		t.Fatalf("ParseSchemaAllowlist() error = %v", err)
	}

	if allowlist.IsWildcard() {
		t.Fatalf("named allowlist unexpectedly marked wildcard")
	}
	if got, want := allowlist.Schemas, []string{"public", "app"}; len(got) != len(want) || got[0] != want[0] || got[1] != want[1] {
		t.Fatalf("Schemas = %#v, want %#v", got, want)
	}
	if allowlist.Permits("other") {
		t.Fatalf("named allowlist permitted unconfigured schema")
	}
}

func TestParseSchemaAllowlistRejectsUnsafeEntries(t *testing.T) {
	for _, raw := range []string{"", "public,", "public,,app", "pg_catalog", "information_schema", "pg_toast", "pg_temp_1"} {
		t.Run(raw, func(t *testing.T) {
			if _, err := ParseSchemaAllowlist(raw); err == nil {
				t.Fatalf("ParseSchemaAllowlist(%q) succeeded, want error", raw)
			}
		})
	}
}
