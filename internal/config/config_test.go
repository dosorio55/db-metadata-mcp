package config

import (
	"os"
	"strings"
	"testing"
	"time"
)

func TestLoadFromEnvParsesRequiredConfigAndDefaults(t *testing.T) {
	t.Setenv(EnvDBURL, " postgres://user:pass@localhost/db ")
	t.Setenv(EnvSchemaAllowlist, "public, app")
	t.Setenv(EnvServerName, "")
	t.Setenv(EnvMaxQueryTimeoutMS, "")
	t.Setenv(EnvLogLevel, "")

	cfg, err := LoadFromEnv()
	if err != nil {
		t.Fatalf("LoadFromEnv() error = %v", err)
	}

	if cfg.DBURL != "postgres://user:pass@localhost/db" {
		t.Fatalf("DBURL was not trimmed/loaded: %q", cfg.DBURL)
	}
	if cfg.ServerName != DefaultServerName {
		t.Fatalf("ServerName = %q, want %q", cfg.ServerName, DefaultServerName)
	}
	if cfg.QueryTimeout != time.Duration(DefaultMaxQueryTimeoutMS)*time.Millisecond {
		t.Fatalf("QueryTimeout = %v, want %dms", cfg.QueryTimeout, DefaultMaxQueryTimeoutMS)
	}
	if !cfg.SchemaAllowlist.Permits("public") || !cfg.SchemaAllowlist.Permits("app") {
		t.Fatalf("allowlist did not permit configured schemas: %#v", cfg.SchemaAllowlist)
	}
}

func TestLoadFromEnvRequiresDBURL(t *testing.T) {
	t.Setenv(EnvDBURL, "")
	t.Setenv(EnvSchemaAllowlist, "public")
	t.Setenv(EnvServerName, "")
	t.Setenv(EnvMaxQueryTimeoutMS, "")

	_, err := LoadFromEnv()
	if err == nil || !strings.Contains(err.Error(), EnvDBURL) {
		t.Fatalf("LoadFromEnv() error = %v, want %s required error", err, EnvDBURL)
	}
}

func TestLoadFromEnvRequiresSchemaAllowlist(t *testing.T) {
	for _, tt := range []struct {
		name string
		set  bool
		val  string
	}{
		{name: "missing", set: false},
		{name: "empty", set: true, val: "  "},
	} {
		t.Run(tt.name, func(t *testing.T) {
			t.Setenv(EnvDBURL, "postgres://user:pass@localhost/db")
			t.Setenv(EnvServerName, "")
			t.Setenv(EnvMaxQueryTimeoutMS, "")
			if tt.set {
				t.Setenv(EnvSchemaAllowlist, tt.val)
			} else {
				old, ok := os.LookupEnv(EnvSchemaAllowlist)
				if err := os.Unsetenv(EnvSchemaAllowlist); err != nil {
					t.Fatalf("Unsetenv(%s): %v", EnvSchemaAllowlist, err)
				}
				t.Cleanup(func() {
					if ok {
						_ = os.Setenv(EnvSchemaAllowlist, old)
					} else {
						_ = os.Unsetenv(EnvSchemaAllowlist)
					}
				})
			}

			_, err := LoadFromEnv()
			if err == nil || !strings.Contains(err.Error(), EnvSchemaAllowlist) {
				t.Fatalf("LoadFromEnv() error = %v, want %s required error", err, EnvSchemaAllowlist)
			}
		})
	}
}

func TestLoadFromEnvParsesExplicitTimeoutAndServerName(t *testing.T) {
	t.Setenv(EnvDBURL, "postgres://user:pass@localhost/db")
	t.Setenv(EnvSchemaAllowlist, "*")
	t.Setenv(EnvServerName, "metadata-dev")
	t.Setenv(EnvMaxQueryTimeoutMS, "1250")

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
