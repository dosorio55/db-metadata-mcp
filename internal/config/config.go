package config

import (
	"encoding/json"
	"fmt"
	"io"
	"os"
	"path/filepath"
	"runtime"
	"strings"
	"time"
)

const (
	DefaultMaxQueryTimeoutMS = 3000
	DefaultConfigFileName    = "db-metadata-mcp.json"
)

// FileConfig is the executable-adjacent JSON contract for db-metadata-mcp.json.
// Return shape after normalization: Config with no database URL exposure through MCP DTOs.
type FileConfig struct {
	ServerName        string               `json:"serverName"`
	LogLevel          string               `json:"logLevel"`
	MaxQueryTimeoutMS int                  `json:"maxQueryTimeoutMs"`
	Databases         []DatabaseFileConfig `json:"databases"`
}

// DatabaseFileConfig is one configured PostgreSQL catalog target in db-metadata-mcp.json.
// schemaAllowlist accepts ["*"] for all non-system schemas or a non-empty list of schema names.
type DatabaseFileConfig struct {
	Name            string   `json:"name"`
	Description     string   `json:"description,omitempty"`
	URL             string   `json:"url"`
	SchemaAllowlist []string `json:"schemaAllowlist"`
}

type Config struct {
	ServerName        string
	LogLevel          string
	MaxQueryTimeoutMS int
	QueryTimeout      time.Duration
	Databases         []DatabaseConfig
}

// DatabaseConfig is the internal, normalized database contract used by lazy pool and repository lookup.
// URL must never be returned from MCP handlers or metadata DTOs.
type DatabaseConfig struct {
	Name            string
	Description     string
	URL             string
	SchemaAllowlist SchemaAllowlist
}

func LoadAdjacentToExecutable() (Config, error) {
	executablePath, err := os.Executable()
	if err != nil {
		return Config{}, fmt.Errorf("locate executable for %s: %w", DefaultConfigFileName, err)
	}

	return LoadFromFile(filepath.Join(filepath.Dir(executablePath), DefaultConfigFileName))
}

// LoadFromFile reads db-metadata-mcp.json and returns a normalized Config.
func LoadFromFile(path string) (Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return Config{}, fmt.Errorf("open %s: %w", DefaultConfigFileName, err)
	}
	defer file.Close()

	info, err := file.Stat()
	if err != nil {
		return Config{}, fmt.Errorf("inspect %s: %w", DefaultConfigFileName, err)
	}
	if !info.Mode().IsRegular() {
		return Config{}, fmt.Errorf("%s must be a regular file", DefaultConfigFileName)
	}
	if runtime.GOOS != "windows" && info.Mode().Perm()&0o077 != 0 {
		return Config{}, fmt.Errorf("%s permissions must not allow group or other access (use 0600)", DefaultConfigFileName)
	}

	var raw FileConfig
	decoder := json.NewDecoder(file)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&raw); err != nil {
		return Config{}, fmt.Errorf("parse %s JSON: %w", DefaultConfigFileName, err)
	}
	var trailing json.RawMessage
	if err := decoder.Decode(&trailing); err != io.EOF {
		if err == nil {
			return Config{}, fmt.Errorf("parse %s JSON: multiple JSON values are not allowed", DefaultConfigFileName)
		}
		return Config{}, fmt.Errorf("parse %s JSON: %w", DefaultConfigFileName, err)
	}

	return NormalizeFileConfig(raw)
}

// NormalizeFileConfig returns Config from FileConfig without opening database connections.
func NormalizeFileConfig(raw FileConfig) (Config, error) {
	serverName := strings.TrimSpace(raw.ServerName)
	if serverName == "" {
		return Config{}, fmt.Errorf("serverName is required")
	}

	timeout, err := normalizeQueryTimeout(raw.MaxQueryTimeoutMS)
	if err != nil {
		return Config{}, err
	}

	databases, err := normalizeDatabaseConfigs(raw.Databases)
	if err != nil {
		return Config{}, err
	}

	return Config{
		ServerName:        serverName,
		LogLevel:          strings.TrimSpace(raw.LogLevel),
		MaxQueryTimeoutMS: int(timeout.Milliseconds()),
		QueryTimeout:      timeout,
		Databases:         databases,
	}, nil
}

func normalizeQueryTimeout(ms int) (time.Duration, error) {
	if ms == 0 {
		return time.Duration(DefaultMaxQueryTimeoutMS) * time.Millisecond, nil
	}
	if ms <= 0 {
		return 0, fmt.Errorf("maxQueryTimeoutMs must be greater than zero")
	}
	if int64(ms) > int64(^uint64(0)>>1)/int64(time.Millisecond) {
		return 0, fmt.Errorf("maxQueryTimeoutMs is too large")
	}

	return time.Duration(ms) * time.Millisecond, nil
}

func normalizeDatabaseConfigs(raw []DatabaseFileConfig) ([]DatabaseConfig, error) {
	if len(raw) == 0 {
		return nil, fmt.Errorf("databases must include at least one database")
	}

	result := make([]DatabaseConfig, 0, len(raw))
	seen := map[string]struct{}{}
	for _, item := range raw {
		name := strings.TrimSpace(item.Name)
		if err := ValidateDatabaseName(name); err != nil {
			return nil, err
		}
		if _, ok := seen[name]; ok {
			return nil, fmt.Errorf("database name %q is duplicated", name)
		}
		seen[name] = struct{}{}

		url := strings.TrimSpace(item.URL)
		if url == "" {
			return nil, fmt.Errorf("database %q url is required", name)
		}

		allowlist, err := ParseSchemaAllowlistEntries(item.SchemaAllowlist)
		if err != nil {
			return nil, fmt.Errorf("database %q schemaAllowlist: %w", name, err)
		}

		result = append(result, DatabaseConfig{
			Name:            name,
			Description:     strings.TrimSpace(item.Description),
			URL:             url,
			SchemaAllowlist: allowlist,
		})
	}

	return result, nil
}
