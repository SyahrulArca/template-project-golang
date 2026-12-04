package infras

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"log"
	"time"

	"go-template-shrl/config"

	_ "github.com/jackc/pgx/v5/stdlib"
)

// NewOptionalPostgres returns nil when POSTGRES_HOST is empty. Once configured, a missing
// POSTGRES_MAX_OPEN_CONNS or a failed ping stops startup instead of running half-wired.
func NewOptionalPostgres(cfg *config.Config) (*sql.DB, func(), error) {
	noop := func() {}
	if cfg == nil || cfg.Postgres.Host == "" {
		log.Println("postgres: not configured, skipping")
		return nil, noop, nil
	}
	pg := cfg.Postgres
	if pg.MaxOpenConns <= 0 {
		return nil, noop, errors.New("postgres: POSTGRES_MAX_OPEN_CONNS must be > 0")
	}

	db, err := sql.Open("pgx", pg.DSN())
	if err != nil {
		return nil, noop, fmt.Errorf("postgres: open: %w", err)
	}
	db.SetMaxOpenConns(pg.MaxOpenConns)
	if pg.MaxIdleConns > 0 { // 0 in database/sql means "keep no idle conns", not "default"
		db.SetMaxIdleConns(pg.MaxIdleConns)
	}
	db.SetConnMaxLifetime(pg.ConnMaxLifetime)
	db.SetConnMaxIdleTime(pg.ConnMaxIdleTime)

	ctx, cancel := context.WithTimeout(context.Background(), 5*time.Second)
	defer cancel()
	if err := db.PingContext(ctx); err != nil {
		_ = db.Close()
		return nil, noop, fmt.Errorf("postgres: ping %s:%s/%s: %w", pg.Host, pg.Port, pg.DBName, err)
	}

	log.Printf("postgres: connected %s/%s (max_open_conns=%d)", pg.Host, pg.DBName, pg.MaxOpenConns)
	return db, func() { _ = db.Close() }, nil
}
