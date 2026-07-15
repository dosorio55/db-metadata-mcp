package main

import (
	"context"
	"fmt"
	"os"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/dbdrivers"
	internalmcp "db-metadata-mcp/internal/mcp"
	"db-metadata-mcp/internal/registry"
	"db-metadata-mcp/internal/store"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	databaseStore, err := store.OpenSQLiteDatabaseStore(ctx, cfg.StorePath)
	if err != nil {
		return fmt.Errorf("open database store: %w", err)
	}
	defer databaseStore.Close()

	factory := dbdrivers.NewPostgresFactory(cfg.QueryTimeout, cfg.DefaultMaxConns)
	databaseRegistry, err := registry.NewDatabaseRegistry(databaseStore, factory)
	if err != nil {
		return fmt.Errorf("build database registry: %w", err)
	}
	defer databaseRegistry.Close()

	if err := databaseRegistry.MountStartupDatabases(ctx); err != nil {
		return fmt.Errorf("mount startup databases: %w", err)
	}

	server, err := internalmcp.NewServer(cfg.ServerName, databaseRegistry)
	if err != nil {
		return fmt.Errorf("build mcp server: %w", err)
	}

	if err := server.Run(ctx); err != nil {
		return fmt.Errorf("run mcp server: %w", err)
	}

	return nil
}
