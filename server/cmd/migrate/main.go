// Command migrate applies the embedded, append-only SQL migrations to the
// database named by DATABASE_URL. Idempotent: already-applied versions are
// skipped. Each migration runs in its own transaction.
package main

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"log/slog"
	"os"
	"sort"

	"github.com/jackc/pgx/v5"

	server "github.com/kanban/server"
	"github.com/kanban/server/internal/logging"
	"github.com/kanban/server/pkg/db"
)

func main() {
	log := logging.New(os.Getenv("LOG_FORMAT"))
	if err := run(context.Background(), log); err != nil {
		log.Error("migration failed", "err", err)
		os.Exit(1)
	}
}

func run(ctx context.Context, log *slog.Logger) error {
	dsn := os.Getenv("DATABASE_URL")
	if dsn == "" {
		return errors.New("DATABASE_URL is required")
	}

	pool, err := db.NewPool(ctx, dsn)
	if err != nil {
		return err
	}
	defer pool.Close()

	if _, err := pool.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			version    TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT now()
		)`); err != nil {
		return fmt.Errorf("ensure schema_migrations: %w", err)
	}

	applied, err := loadApplied(ctx, pool)
	if err != nil {
		return err
	}

	files, err := migrationFiles()
	if err != nil {
		return err
	}

	pending := 0
	for _, name := range files {
		version := versionOf(name)
		if applied[version] {
			continue
		}
		sqlBytes, err := server.MigrationsFS.ReadFile("migrations/" + name)
		if err != nil {
			return fmt.Errorf("read %s: %w", name, err)
		}
		if err := applyOne(ctx, pool, version, string(sqlBytes)); err != nil {
			return fmt.Errorf("apply %s: %w", name, err)
		}
		log.Info("applied migration", "version", version)
		pending++
	}

	if pending == 0 {
		log.Info("database is up to date", "applied", len(applied))
	} else {
		log.Info("migrations complete", "newly_applied", pending)
	}
	return nil
}

func applyOne(ctx context.Context, pool interface {
	Begin(context.Context) (pgx.Tx, error)
}, version, sqlText string) error {
	tx, err := pool.Begin(ctx)
	if err != nil {
		return err
	}
	defer tx.Rollback(ctx) //nolint:errcheck // no-op after Commit

	if _, err := tx.Exec(ctx, sqlText); err != nil {
		return err
	}
	if _, err := tx.Exec(ctx,
		`INSERT INTO schema_migrations (version) VALUES ($1)`, version); err != nil {
		return err
	}
	return tx.Commit(ctx)
}

func loadApplied(ctx context.Context, pool interface {
	Query(context.Context, string, ...any) (pgx.Rows, error)
}) (map[string]bool, error) {
	rows, err := pool.Query(ctx, `SELECT version FROM schema_migrations`)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	applied := map[string]bool{}
	for rows.Next() {
		var v string
		if err := rows.Scan(&v); err != nil {
			return nil, err
		}
		applied[v] = true
	}
	return applied, rows.Err()
}

func migrationFiles() ([]string, error) {
	entries, err := fs.ReadDir(server.MigrationsFS, "migrations")
	if err != nil {
		return nil, err
	}
	var names []string
	for _, e := range entries {
		if !e.IsDir() {
			names = append(names, e.Name())
		}
	}
	sort.Strings(names) // lexical order == numeric order for zero-padded names
	return names, nil
}

// versionOf returns the leading numeric id, e.g. "0001_init.sql" -> "0001".
func versionOf(filename string) string {
	for i, r := range filename {
		if r == '_' || r == '.' {
			return filename[:i]
		}
	}
	return filename
}
