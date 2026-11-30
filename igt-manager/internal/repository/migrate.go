package repository

import (
	"context"
	"database/sql"
	"embed"
	"fmt"
	"io/fs"
	"sort"
	"strings"
)

//go:embed migrations/*.sql
var migrationFiles embed.FS

func RunMigrations(ctx context.Context, db *sql.DB) error {

	_, err := db.ExecContext(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			script TEXT PRIMARY KEY,
			created TIMESTAMP DEFAULT CURRENT_TIMESTAMP
		)
	`)

	if err != nil {
		return fmt.Errorf("create schema_migrations table: %w", err)
	}

	entries, err := fs.Glob(migrationFiles, "migrations/*.sql")

	if err != nil {
		return fmt.Errorf("glob migrations: %w", err)
	}

	sort.Strings(entries)

	for _, path := range entries {

		script := strings.TrimSuffix(path, ".up.sql")

		var exists int

		err := db.QueryRowContext(
			ctx,
			`SELECT 1 FROM schema_migrations WHERE script = ?`,
			script,
		).Scan(&exists)

		if err == nil {
			continue
		}

		if err != sql.ErrNoRows {
			return fmt.Errorf("check migration %s: %w", script, err)
		}

		sqlBytes, err := migrationFiles.ReadFile(path)

		if err != nil {
			return fmt.Errorf("read migration %s: %w", path, err)
		}

		tx, err := db.BeginTx(ctx, nil)

		if err != nil {
			return fmt.Errorf("begin tx for %s: %w", script, err)
		}

		if _, err := tx.ExecContext(ctx, string(sqlBytes)); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("exec migration %s: %w", path, err)
		}

		if _, err := tx.ExecContext(
			ctx,
			`INSERT INTO schema_migrations (script) VALUES (?)`,
			script,
		); err != nil {
			_ = tx.Rollback()
			return fmt.Errorf("record migration %s: %w", script, err)
		}

		if err := tx.Commit(); err != nil {
			return fmt.Errorf("commit migration %s: %w", script, err)
		}
	}

	return nil
}
