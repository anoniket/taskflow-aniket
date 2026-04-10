// Package testutil provides shared test helpers for integration tests.
// Keeps each domain package's *_test.go file focused on the test scenarios
// rather than boilerplate database setup.
package testutil

import (
	"context"
	"errors"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"testing"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"

	"github.com/anoniket/taskflow/backend/internal/config"
)

// TestConfig returns a Config suitable for tests: fast bcrypt cost 4, a fixed
// JWT secret, and the database URL from TEST_DATABASE_URL.
func TestConfig(t *testing.T) *config.Config {
	t.Helper()
	dbURL := os.Getenv("TEST_DATABASE_URL")
	if dbURL == "" {
		t.Skip("TEST_DATABASE_URL not set — skipping integration tests. Set it to a postgres URL like postgres://taskflow:taskflow_dev_password@localhost:5432/taskflow_test?sslmode=disable")
	}
	return &config.Config{
		DatabaseURL: dbURL,
		JWTSecret:   "a-test-jwt-secret-that-is-at-least-32-characters-long",
		Port:        "8080",
		BcryptCost:  4, // fast for tests; config.Load requires >=12 in production
	}
}

// SetupTestDB connects to the test database (creating it if necessary),
// applies all migrations, and returns a ready pool. The caller is responsible
// for calling pool.Close().
func SetupTestDB(t *testing.T) *pgxpool.Pool {
	t.Helper()
	cfg := TestConfig(t)
	ctx := context.Background()

	if err := ensureTestDBExists(ctx, cfg.DatabaseURL); err != nil {
		t.Fatalf("ensure test db exists: %v", err)
	}

	pool, err := pgxpool.New(ctx, cfg.DatabaseURL)
	if err != nil {
		t.Fatalf("connect to test db: %v", err)
	}

	if err := applyMigrations(ctx, pool, findMigrationsDir(t)); err != nil {
		pool.Close()
		t.Fatalf("apply migrations: %v", err)
	}

	return pool
}

// TruncateAll empties the three main tables in dependency order, leaving
// schema and indexes intact. Used between tests for a clean slate without
// the cost of re-running migrations.
func TruncateAll(t *testing.T, pool *pgxpool.Pool) {
	t.Helper()
	ctx := context.Background()
	_, err := pool.Exec(ctx, "TRUNCATE TABLE tasks, projects, users RESTART IDENTITY CASCADE")
	if err != nil {
		t.Fatalf("truncate tables: %v", err)
	}
}

// ----- unexported helpers -----

func ensureTestDBExists(ctx context.Context, dbURL string) error {
	cfg, err := pgx.ParseConfig(dbURL)
	if err != nil {
		return err
	}
	targetDB := cfg.Database
	cfg.Database = "postgres"

	conn, err := pgx.ConnectConfig(ctx, cfg)
	if err != nil {
		return err
	}
	defer conn.Close(ctx)

	// Identifiers can't be parameters in PostgreSQL, but the database name
	// comes from a trusted source (the developer's env var). Use pgx.Identifier
	// to correctly quote it.
	ident := pgx.Identifier{targetDB}.Sanitize()
	_, err = conn.Exec(ctx, "CREATE DATABASE "+ident)
	if err != nil {
		// "already exists" errors are expected and harmless.
		if strings.Contains(err.Error(), "already exists") {
			return nil
		}
		return err
	}
	return nil
}

func findMigrationsDir(t *testing.T) string {
	t.Helper()
	wd, err := os.Getwd()
	if err != nil {
		t.Fatalf("get working directory: %v", err)
	}
	dir := wd
	for i := 0; i < 6; i++ {
		candidate := filepath.Join(dir, "migrations")
		if info, err := os.Stat(candidate); err == nil && info.IsDir() {
			return candidate
		}
		parent := filepath.Dir(dir)
		if parent == dir {
			break
		}
		dir = parent
	}
	t.Fatalf("could not find migrations/ directory starting from %s", wd)
	return ""
}

func applyMigrations(ctx context.Context, pool *pgxpool.Pool, migDir string) error {
	// Drop everything via down migrations in reverse order first (ignoring errors
	// since the schema may be partial or empty).
	downFiles, err := listMigrationFiles(migDir, ".down.sql")
	if err != nil {
		return err
	}
	sort.Sort(sort.Reverse(sort.StringSlice(downFiles)))
	for _, f := range downFiles {
		content, err := os.ReadFile(f)
		if err != nil {
			continue
		}
		// Best effort: ignore errors from drops that target non-existent objects.
		_, _ = pool.Exec(ctx, string(content))
	}

	// Apply all up migrations in order.
	upFiles, err := listMigrationFiles(migDir, ".up.sql")
	if err != nil {
		return err
	}
	sort.Strings(upFiles)
	for _, f := range upFiles {
		content, err := os.ReadFile(f)
		if err != nil {
			return err
		}
		if _, err := pool.Exec(ctx, string(content)); err != nil {
			return errors.New("apply " + filepath.Base(f) + ": " + err.Error())
		}
	}
	return nil
}

func listMigrationFiles(dir, suffix string) ([]string, error) {
	entries, err := os.ReadDir(dir)
	if err != nil {
		return nil, err
	}
	var files []string
	for _, e := range entries {
		if strings.HasSuffix(e.Name(), suffix) {
			files = append(files, filepath.Join(dir, e.Name()))
		}
	}
	return files, nil
}
