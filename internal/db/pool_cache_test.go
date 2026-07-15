package db

import (
	"context"
	"errors"
	"fmt"
	"sync"
	"sync/atomic"
	"testing"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"

	"db-metadata-mcp/internal/config"
)

func TestNewPoolCacheDoesNotOpenPoolsAtConstruction(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	opens := int32(0)
	_, err := NewPoolCacheWithFactory(cfg, countingFactory(&opens, 0))
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}
	if opens != 0 {
		t.Fatalf("factory called %d times at construction, want 0", opens)
	}
}

func TestPoolCacheGetOpensOnceUnderConcurrentLoad(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	opens := int32(0)
	cache, err := NewPoolCacheWithFactory(cfg, countingFactory(&opens, 0))
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}

	var wg sync.WaitGroup
	pools := make([]*pgxpool.Pool, 10)
	errs := make([]error, 10)
	for i := range pools {
		wg.Add(1)
		go func(i int) {
			defer wg.Done()
			pools[i], errs[i] = cache.Get(context.Background(), "demo")
		}(i)
	}
	wg.Wait()

	if opens != 1 {
		t.Fatalf("factory called %d times, want 1", opens)
	}
	for i, err := range errs {
		if err != nil {
			t.Fatalf("goroutine %d Get error = %v", i, err)
		}
		if pools[i] == nil {
			t.Fatalf("goroutine %d pool is nil", i)
		}
		if pools[i] != pools[0] {
			t.Fatalf("goroutine %d got a different pool", i)
		}
	}
}

func TestPoolCacheGetCachesPerDatabase(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "alpha", URL: "postgres://localhost/alpha", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
			{Name: "beta", URL: "postgres://localhost/beta", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"app"}}},
		},
	}

	opens := int32(0)
	cache, err := NewPoolCacheWithFactory(cfg, countingFactory(&opens, 0))
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}
	ctx := context.Background()

	alpha1, err := cache.Get(ctx, "alpha")
	if err != nil {
		t.Fatalf("Get(alpha) error = %v", err)
	}
	alpha2, err := cache.Get(ctx, "alpha")
	if err != nil {
		t.Fatalf("Get(alpha) second error = %v", err)
	}
	beta1, err := cache.Get(ctx, "beta")
	if err != nil {
		t.Fatalf("Get(beta) error = %v", err)
	}
	beta2, err := cache.Get(ctx, "beta")
	if err != nil {
		t.Fatalf("Get(beta) second error = %v", err)
	}

	if alpha1 != alpha2 {
		t.Fatalf("alpha pools are not cached")
	}
	if beta1 != beta2 {
		t.Fatalf("beta pools are not cached")
	}
	if alpha1 == beta1 {
		t.Fatalf("alpha and beta share the same pool")
	}
	if opens != 2 {
		t.Fatalf("factory called %d times, want 2", opens)
	}
}

func TestPoolCacheGetLeavesOtherDatabasesDormant(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "active", URL: "postgres://localhost/active", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
			{Name: "dormant", URL: "postgres://localhost/dormant", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"app"}}},
		},
	}

	opens := map[string]int{}
	var mu sync.Mutex
	factory := func(ctx context.Context, database config.DatabaseConfig, timeout time.Duration) (*pgxpool.Pool, error) {
		mu.Lock()
		opens[database.Name]++
		mu.Unlock()
		return newDummyPool(ctx)
	}

	cache, err := NewPoolCacheWithFactory(cfg, factory)
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}

	if _, err := cache.Get(context.Background(), "active"); err != nil {
		t.Fatalf("Get(active) error = %v", err)
	}
	mu.Lock()
	dormantOpens := opens["dormant"]
	mu.Unlock()
	if dormantOpens != 0 {
		t.Fatalf("dormant database factory called %d times, want 0", dormantOpens)
	}
}

func TestPoolCacheGetRetriesAfterFailure(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "flaky", URL: "postgres://localhost/flaky", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	failCount := int32(0)
	factory := func(ctx context.Context, database config.DatabaseConfig, timeout time.Duration) (*pgxpool.Pool, error) {
		if atomic.AddInt32(&failCount, 1) == 1 {
			return nil, errors.New("connection refused")
		}
		return newDummyPool(ctx)
	}

	cache, err := NewPoolCacheWithFactory(cfg, factory)
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}
	ctx := context.Background()

	_, err = cache.Get(ctx, "flaky")
	if err == nil {
		t.Fatalf("Get() succeeded, want error")
	}

	pool, err := cache.Get(ctx, "flaky")
	if err != nil {
		t.Fatalf("Get() after retry error = %v", err)
	}
	if pool == nil {
		t.Fatalf("Get() after retry returned nil pool")
	}
}

func TestPoolCacheGetRejectsUnknownDatabase(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	cache, err := NewPoolCacheWithFactory(cfg, countingFactory(nil, 0))
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}

	_, err = cache.Get(context.Background(), "missing")
	if err == nil || err.Error() != `database "missing" is not configured` {
		t.Fatalf("Get() error = %v, want unknown database error", err)
	}
}

func TestPoolCacheGetRejectsNilContext(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	cache, err := NewPoolCacheWithFactory(cfg, countingFactory(nil, 0))
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}

	_, err = cache.Get(nil, "demo")
	if err == nil || err.Error() != "context is required" {
		t.Fatalf("Get(nil) error = %v, want context required error", err)
	}
}

func TestPoolCacheClosePreventsNewGets(t *testing.T) {
	cfg := config.Config{
		ServerName:   "test",
		QueryTimeout: time.Second,
		Databases: []config.DatabaseConfig{
			{Name: "demo", URL: "postgres://localhost/db", SchemaAllowlist: config.SchemaAllowlist{Schemas: []string{"public"}}},
		},
	}

	cache, err := NewPoolCacheWithFactory(cfg, countingFactory(nil, 0))
	if err != nil {
		t.Fatalf("NewPoolCacheWithFactory() error = %v", err)
	}

	if err := cache.Close(); err != nil {
		t.Fatalf("Close() error = %v", err)
	}
	if err := cache.Close(); err != nil {
		t.Fatalf("second Close() error = %v", err)
	}

	_, err = cache.Get(context.Background(), "demo")
	if err == nil || err.Error() != "pool cache is closed" {
		t.Fatalf("Get() after Close error = %v, want closed error", err)
	}
}

func countingFactory(opens *int32, delay time.Duration) PoolFactory {
	return func(ctx context.Context, database config.DatabaseConfig, timeout time.Duration) (*pgxpool.Pool, error) {
		if opens != nil {
			atomic.AddInt32(opens, 1)
		}
		if delay > 0 {
			select {
			case <-time.After(delay):
			case <-ctx.Done():
				return nil, ctx.Err()
			}
		}
		return newDummyPool(ctx)
	}
}

func newDummyPool(ctx context.Context) (*pgxpool.Pool, error) {
	cfg, err := pgxpool.ParseConfig("postgres://localhost:1/postgres?sslmode=disable")
	if err != nil {
		return nil, fmt.Errorf("parse dummy config: %w", err)
	}
	return pgxpool.NewWithConfig(ctx, cfg)
}
