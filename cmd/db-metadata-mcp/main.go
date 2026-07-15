package main

import (
	"context"
	"fmt"
	"os"

	"db-metadata-mcp/internal/config"
	"db-metadata-mcp/internal/db"
	internalmcp "db-metadata-mcp/internal/mcp"
)

func main() {
	ctx := context.Background()
	if err := run(ctx); err != nil {
		fmt.Fprintln(os.Stderr, err.Error())
		os.Exit(1)
	}
}

func run(ctx context.Context) error {
	cfg, err := config.LoadAdjacentToExecutable()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	pools, err := db.NewPoolCache(cfg)
	if err != nil {
		return fmt.Errorf("build pool cache: %w", err)
	}
	defer func() { _ = pools.Close() }()

	repository, err := db.NewMultiDatabaseCatalog(cfg, pools)
	if err != nil {
		return fmt.Errorf("build metadata catalog: %w", err)
	}
	server, err := internalmcp.NewServer(cfg.ServerName, repository)
	if err != nil {
		return fmt.Errorf("build mcp server: %w", err)
	}

	if err := server.Run(ctx); err != nil {
		return fmt.Errorf("run mcp server: %w", err)
	}

	return nil
}
