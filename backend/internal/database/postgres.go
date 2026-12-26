package database

import (
	"context"
	"fmt"
	"log"
	"os"
	"path/filepath"
	"sort"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
)

type DB struct {
	Pool *pgxpool.Pool
}

func Connect(databaseURL string) (*DB, error) {
	poolConfig, err := pgxpool.ParseConfig(databaseURL)
	if err != nil {
		return nil, fmt.Errorf("unable to parse database URL: %w", err)
	}

	pool, err := pgxpool.NewWithConfig(context.Background(), poolConfig)
	if err != nil {
		return nil, fmt.Errorf("unable to create connection pool: %w", err)
	}

	// Test connection
	if err := pool.Ping(context.Background()); err != nil {
		return nil, fmt.Errorf("unable to ping database: %w", err)
	}

	return &DB{Pool: pool}, nil
}

func (db *DB) Close() {
	db.Pool.Close()
}

func (db *DB) Ping(ctx context.Context) error {
	return db.Pool.Ping(ctx)
}

func RunMigrations(db *pgxpool.Pool, migrationsDir string) error {
	ctx, cancel := context.WithTimeout(context.Background(), 30*time.Second)
	_, err := db.Exec(ctx, `
		CREATE TABLE IF NOT EXISTS schema_migrations (
			filename TEXT PRIMARY KEY,
			applied_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
		)
	`)
	cancel()
	if err != nil {
		return fmt.Errorf("failed to ensure schema_migrations table: %w", err)
	}

	entries, err := os.ReadDir(migrationsDir)
	if err != nil {
		return fmt.Errorf("failed to read migrations dir %s: %w", migrationsDir, err)
	}

	var files []string
	for _, entry := range entries {
		if !entry.IsDir() && strings.HasSuffix(entry.Name(), ".sql") {
			files = append(files, entry.Name())
		}
	}
	sort.Strings(files)

	for _, file := range files {
		ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		var alreadyApplied bool
		checkErr := db.QueryRow(ctx, `SELECT EXISTS (SELECT 1 FROM schema_migrations WHERE filename = $1)`, file).Scan(&alreadyApplied)
		cancel()
		if checkErr != nil {
			return fmt.Errorf("failed to check migration status for %s: %w", file, checkErr)
		}
		if alreadyApplied {
			continue
		}

		path := filepath.Join(migrationsDir, file)
		content, err := os.ReadFile(path)
		if err != nil {
			log.Printf("[MIGRATIONS] Error reading file %s: %v\n", file, err)
			continue
		}

		ctx, cancel = context.WithTimeout(context.Background(), 30*time.Second)
		_, err = db.Exec(ctx, string(content))
		cancel()
		if err != nil {
			log.Printf("[MIGRATIONS] Executed %s (notice/error): %v\n", file, err)
			continue
		}

		ctx, cancel = context.WithTimeout(context.Background(), 10*time.Second)
		_, recordErr := db.Exec(ctx, `INSERT INTO schema_migrations (filename) VALUES ($1) ON CONFLICT (filename) DO NOTHING`, file)
		cancel()
		if recordErr != nil {
			return fmt.Errorf("failed to record migration %s: %w", file, recordErr)
		}
		log.Printf("[MIGRATIONS] Applied %s successfully\n", file)
	}
	return nil
}
