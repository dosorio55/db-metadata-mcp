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
	DefaultMaxConns         = int32(4)
	EnvStorePath            = "DB_MODEL_ACCESS_STORE"
	EnvServerName            = "MCP_SERVER_NAME"
	EnvMaxQueryTimeoutMS     = "DB_MAX_QUERY_TIMEOUT_MS"
	EnvDefaultMaxConns       = "DB_DEFAULT_MAX_CONNS"
	EnvLogLevel              = "LOG_LEVEL"
)

type Config struct {
	StorePath       string
	ServerName      string
	QueryTimeout    time.Duration
	LogLevel        string
	DefaultMaxConns int32
}

func LoadFromEnv() (Config, error) {
	storePath := strings.TrimSpace(os.Getenv(EnvStorePath))
	if storePath == "" {
		return Config{}, fmt.Errorf("%s is required", EnvStorePath)
	}

	timeout, err := loadQueryTimeout()
	if err != nil {
		return Config{}, err
	}

	serverName := strings.TrimSpace(os.Getenv(EnvServerName))
	if serverName == "" {
		serverName = DefaultServerName
	}
	defaultMaxConns, err := loadDefaultMaxConns()
	if err != nil {
		return Config{}, err
	}

	return Config{
		StorePath:       storePath,
		ServerName:      serverName,
		QueryTimeout:    timeout,
		LogLevel:        strings.TrimSpace(os.Getenv(EnvLogLevel)),
		DefaultMaxConns: defaultMaxConns,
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

func loadDefaultMaxConns() (int32, error) {
	raw := strings.TrimSpace(os.Getenv(EnvDefaultMaxConns))
	if raw == "" {
		return DefaultMaxConns, nil
	}

	maxConns, err := strconv.ParseInt(raw, 10, 32)
	if err != nil {
		return 0, fmt.Errorf("%s must be a valid integer value: %w", EnvDefaultMaxConns, err)
	}
	if maxConns <= 0 {
		return 0, fmt.Errorf("%s must be greater than zero", EnvDefaultMaxConns)
	}

	return int32(maxConns), nil
}
