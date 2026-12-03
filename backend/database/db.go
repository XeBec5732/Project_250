// Package database opens the PostgreSQL connection pool and runs migrations.
package database

import (
	"context"
	"database/sql"
	"fmt"
	"log/slog"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib" // registers the "pgx" database/sql driver
)

// Open creates a pooled *sql.DB and waits (up to ~60s) for PostgreSQL to accept
// connections — useful when started by Docker Compose alongside the database.
func Open(url string, maxConns int) (*sql.DB, error) {
	db, err := sql.Open("pgx", url)
	if err != nil {
		return nil, fmt.Errorf("open database: %w", err)
	}
	db.SetMaxOpenConns(maxConns)
	db.SetMaxIdleConns(maxConns / 2)
	db.SetConnMaxLifetime(30 * time.Minute)
	db.SetConnMaxIdleTime(5 * time.Minute)

	var lastErr error
	for attempt := 1; attempt <= 30; attempt++ {
		ctx, cancel := context.WithTimeout(context.Background(), 3*time.Second)
		lastErr = db.PingContext(ctx)
		cancel()
		if lastErr == nil {
			return db, nil
		}
		slog.Warn("database not ready, retrying", "attempt", attempt, "error", lastErr)
		time.Sleep(2 * time.Second)
	}
	db.Close()
	return nil, fmt.Errorf("database unreachable: %w", lastErr)
}
