package postgres

import (
	"context"
	"database/sql"
	"fmt"
	"strings"
	"time"

	_ "github.com/jackc/pgx/v5/stdlib"
)

func Open(databaseURL string) (*sql.DB, error) {
	return OpenWithSettings(databaseURL, 10, 30*time.Minute)
}

// OpenWithSettings opens a PostgreSQL connection pool with explicit limits.
// For Supabase pooler connections keep MaxOpenConns modest.
func OpenWithSettings(databaseURL string, maxOpenConns int, connMaxLifetime time.Duration) (*sql.DB, error) {
	if strings.TrimSpace(databaseURL) == "" {
		return nil, fmt.Errorf("database URL is required")
	}
	db, err := sql.Open("pgx", databaseURL)
	if err != nil {
		return nil, err
	}
	if maxOpenConns <= 0 {
		maxOpenConns = 10
	}
	maxIdle := maxOpenConns / 2
	if maxIdle < 1 {
		maxIdle = 1
	}
	if maxIdle > 5 {
		maxIdle = 5
	}
	db.SetMaxOpenConns(maxOpenConns)
	db.SetMaxIdleConns(maxIdle)
	db.SetConnMaxLifetime(connMaxLifetime)
	db.SetConnMaxIdleTime(5 * time.Minute)
	ctx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, err
	}
	return db, nil
}
