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
	cfg, err := config.LoadFromEnv()
	if err != nil {
		return fmt.Errorf("load config: %w", err)
	}

	pool, err := db.NewPool(ctx, cfg)
	if err != nil {
		return fmt.Errorf("open metadata pool: %w", err)
	}
	defer pool.Close()

	repository := db.NewCatalogRepository(pool, cfg.QueryTimeout, cfg.SchemaAllowlist)
	server, err := internalmcp.NewServer(cfg.ServerName, repository)
	if err != nil {
		return fmt.Errorf("build mcp server: %w", err)
	}

	if err := server.Run(ctx); err != nil {
		return fmt.Errorf("run mcp server: %w", err)
	}

	return nil
}
