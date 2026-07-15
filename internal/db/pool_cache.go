package db

import (
	"context"
	"fmt"
	"sync"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"db-metadata-mcp/internal/config"
)

type PoolFactory func(ctx context.Context, database config.DatabaseConfig, timeout time.Duration) (*pgxpool.Pool, error)

type PoolCache struct {
	mu        sync.Mutex
	databases map[string]config.DatabaseConfig
	pools     map[string]*pgxpool.Pool
	opening   map[string]*poolOpen
	timeout   time.Duration
	factory   PoolFactory
	closed    bool
}

type poolOpen struct {
	done      chan struct{}
	cancel    context.CancelFunc
	pool      *pgxpool.Pool
	err       error
	completed bool
}

func NewPoolCache(cfg config.Config) (*PoolCache, error) {
	return NewPoolCacheWithFactory(cfg, NewPool)
}

// NewPoolCacheWithFactory returns a lazy, concurrency-safe cache without opening any database connections.
func NewPoolCacheWithFactory(cfg config.Config, factory PoolFactory) (*PoolCache, error) {
	if factory == nil {
		return nil, fmt.Errorf("pool factory is required")
	}

	databases := make(map[string]config.DatabaseConfig, len(cfg.Databases))
	for _, database := range cfg.Databases {
		databases[database.Name] = database
	}

	return &PoolCache{
		databases: databases,
		pools:     map[string]*pgxpool.Pool{},
		opening:   map[string]*poolOpen{},
		timeout:   cfg.QueryTimeout,
		factory:   factory,
	}, nil
}

// Get returns a cached pool for database or opens exactly one pool concurrently for that name.
// Contract: unavailable databases return request-scoped errors and never prevent process startup.
func (c *PoolCache) Get(ctx context.Context, database string) (*pgxpool.Pool, error) {
	if ctx == nil {
		return nil, fmt.Errorf("context is required")
	}

	c.mu.Lock()
	databaseConfig, ok := c.databases[database]
	if !ok {
		c.mu.Unlock()
		return nil, fmt.Errorf("database %q is not configured", database)
	}
	if c.closed {
		c.mu.Unlock()
		return nil, fmt.Errorf("pool cache is closed")
	}
	if pool := c.pools[database]; pool != nil {
		c.mu.Unlock()
		return pool, nil
	}
	if opening := c.opening[database]; opening != nil {
		c.mu.Unlock()
		select {
		case <-ctx.Done():
			return nil, fmt.Errorf("wait for database %q pool: %w", database, ctx.Err())
		case <-opening.done:
			if err := ctx.Err(); err != nil {
				return nil, fmt.Errorf("wait for database %q pool: %w", database, err)
			}
			return opening.pool, opening.err
		}
	}

	openCtx, cancel := context.WithCancel(ctx)
	opening := &poolOpen{done: make(chan struct{}), cancel: cancel}
	c.opening[database] = opening
	c.mu.Unlock()

	pool, err := c.factory(openCtx, databaseConfig, c.timeout)
	cancel()
	if err == nil && pool == nil {
		err = fmt.Errorf("factory returned no pool")
	}
	if err != nil {
		if pool != nil {
			pool.Close()
			pool = nil
		}
		err = fmt.Errorf("open database %q pool: %w", database, err)
	}

	c.mu.Lock()
	if opening.completed {
		c.mu.Unlock()
		if pool != nil {
			pool.Close()
		}
		return nil, opening.err
	}
	delete(c.opening, database)
	if err == nil {
		c.pools[database] = pool
	}
	opening.pool = pool
	opening.err = err
	opening.completed = true
	close(opening.done)
	c.mu.Unlock()

	return pool, err
}

// Close prevents new opens, wakes waiters, and closes cached or late-opened pools.
func (c *PoolCache) Close() error {
	c.mu.Lock()
	if c.closed {
		c.mu.Unlock()
		return nil
	}
	c.closed = true
	pools := make([]*pgxpool.Pool, 0, len(c.pools))
	for name, pool := range c.pools {
		if pool != nil {
			pools = append(pools, pool)
		}
		delete(c.pools, name)
	}
	for name, opening := range c.opening {
		opening.cancel()
		opening.err = fmt.Errorf("pool cache is closed")
		opening.completed = true
		close(opening.done)
		delete(c.opening, name)
	}
	c.mu.Unlock()

	for _, pool := range pools {
		pool.Close()
	}

	return nil
}
