package config

import (
	"fmt"
	"os"
	"strconv"
	"strings"
	"time"
)

const (
	DefaultServerName        = "db-metadata-mcp"
	DefaultMaxQueryTimeoutMS = 3000
	EnvDBURL                 = "DB_URL"
	EnvSchemaAllowlist       = "DB_SCHEMA_ALLOWLIST"
	EnvServerName            = "MCP_SERVER_NAME"
	EnvMaxQueryTimeoutMS     = "DB_MAX_QUERY_TIMEOUT_MS"
	EnvLogLevel              = "LOG_LEVEL"
)

type Config struct {
	DBURL           string
	SchemaAllowlist SchemaAllowlist
	ServerName      string
	QueryTimeout    time.Duration
	LogLevel        string
}

func LoadFromEnv() (Config, error) {
	rawAllowlist := strings.TrimSpace(os.Getenv(EnvSchemaAllowlist))
	allowlist, err := ParseSchemaAllowlist(rawAllowlist)
	if err != nil {
		return Config{}, fmt.Errorf("parse %s: %w", EnvSchemaAllowlist, err)
	}

	dbURL := strings.TrimSpace(os.Getenv(EnvDBURL))
	if dbURL == "" {
		return Config{}, fmt.Errorf("%s is required", EnvDBURL)
	}

	timeout, err := loadQueryTimeout()
	if err != nil {
		return Config{}, err
	}

	serverName := strings.TrimSpace(os.Getenv(EnvServerName))
	if serverName == "" {
		serverName = DefaultServerName
	}

	return Config{
		DBURL:           dbURL,
		SchemaAllowlist: allowlist,
		ServerName:      serverName,
		QueryTimeout:    timeout,
		LogLevel:        strings.TrimSpace(os.Getenv(EnvLogLevel)),
	}, nil
}

func loadQueryTimeout() (time.Duration, error) {
	raw := strings.TrimSpace(os.Getenv(EnvMaxQueryTimeoutMS))
	if raw == "" {
		return time.Duration(DefaultMaxQueryTimeoutMS) * time.Millisecond, nil
	}

	ms, err := strconv.Atoi(raw)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer milliseconds value: %w", EnvMaxQueryTimeoutMS, err)
	}
	if ms <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", EnvMaxQueryTimeoutMS)
	}

	return time.Duration(ms) * time.Millisecond, nil
}
