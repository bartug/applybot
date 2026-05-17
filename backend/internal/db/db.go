// Package db — Postgres connection + migrations.
package db

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"os"
	"path/filepath"
	"runtime"
	"time"

	"github.com/golang-migrate/migrate/v4"
	_ "github.com/golang-migrate/migrate/v4/database/postgres" // db driver
	_ "github.com/golang-migrate/migrate/v4/source/file"       // file:// source

	"github.com/jackc/pgx/v5/pgxpool"
)

// Pool is the application-wide Postgres connection pool.
type Pool struct {
	*pgxpool.Pool
}

// Connect opens a pgxpool to the given DSN with retry.
func Connect(ctx context.Context, dsn string) (*Pool, error) {
	if dsn == "" {
		return nil, errors.New("DATABASE_URL boş")
	}

	cfg, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, fmt.Errorf("dsn parse: %w", err)
	}
	cfg.MaxConns = 10
	cfg.MinConns = 1
	cfg.MaxConnLifetime = 30 * time.Minute
	cfg.MaxConnIdleTime = 5 * time.Minute

	var pool *pgxpool.Pool
	deadline := time.Now().Add(30 * time.Second)
	var lastErr error
	for attempt := 0; time.Now().Before(deadline); attempt++ {
		pool, lastErr = pgxpool.NewWithConfig(ctx, cfg)
		if lastErr == nil {
			if pingErr := pool.Ping(ctx); pingErr == nil {
				slog.Info("postgres connected", "attempt", attempt+1)
				return &Pool{Pool: pool}, nil
			}
			lastErr = pool.Ping(ctx)
			pool.Close()
		}
		slog.Warn("postgres connect retry", "attempt", attempt+1, "err", lastErr)
		time.Sleep(2 * time.Second)
	}
	return nil, fmt.Errorf("postgres connect timed out: %w", lastErr)
}

// MigrateUp runs all up migrations from backend/migrations/.
func MigrateUp(dsn string) error {
	migrationsDir, err := findMigrationsDir()
	if err != nil {
		return fmt.Errorf("find migrations: %w", err)
	}

	sourceURL := "file://" + migrationsDir
	m, err := migrate.New(sourceURL, dsn)
	if err != nil {
		return fmt.Errorf("migrate init: %w", err)
	}
	defer func() { _, _ = m.Close() }()

	if err := m.Up(); err != nil && !errors.Is(err, migrate.ErrNoChange) {
		return fmt.Errorf("migrate up: %w", err)
	}
	version, dirty, _ := m.Version()
	slog.Info("migrations applied", "version", version, "dirty", dirty, "dir", migrationsDir)
	return nil
}

// findMigrationsDir locates backend/migrations relative to caller or cwd.
func findMigrationsDir() (string, error) {
	// 1) Çalışma dizininde "migrations" var mı? (cd backend && go run ./cmd/api senaryosu)
	if abs, err := filepath.Abs("migrations"); err == nil {
		if dirExists(abs) {
			return abs, nil
		}
	}

	// 2) Caller'a göre (runtime.Caller) bul
	_, file, _, ok := runtime.Caller(0)
	if ok {
		// db.go is at backend/internal/db/db.go → go up 2 to reach backend
		dir := filepath.Join(filepath.Dir(file), "..", "..", "migrations")
		if abs, err := filepath.Abs(dir); err == nil {
			if dirExists(abs) {
				return abs, nil
			}
		}
	}

	return "", errors.New("migrations dizini bulunamadı (cwd veya runtime caller)")
}

func dirExists(p string) bool {
	info, err := os.Stat(p)
	return err == nil && info.IsDir()
}
