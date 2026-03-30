package db

import (
	"context"
	"database/sql"
	"fmt"
	"net"
	"time"

	"github.com/go-sql-driver/mysql"
	"github.com/rs/zerolog"

	"github.com/prisma-ddti/slims-mcp/internal/config"
)

const correlationID = "a0eebc99-9c0b-4ef8-bb6d-6bb9bd380a11"

type DB struct {
	pool   *sql.DB
	logger zerolog.Logger
}

func New(ctx context.Context, cfg *config.Config, logger zerolog.Logger) (*DB, error) {
	mysqlCfg := mysql.Config{
		User:                 cfg.DBUser,
		Passwd:               cfg.DBPass,
		Net:                  "tcp",
		Addr:                 net.JoinHostPort(cfg.DBHost, fmt.Sprintf("%d", cfg.DBPort)),
		DBName:               cfg.DBName,
		ParseTime:            true,
		MultiStatements:      true,
		AllowNativePasswords: true,
	}

	pool, err := sql.Open("mysql", mysqlCfg.FormatDSN())
	if err != nil {
		logger.Error().Str("id", correlationID).Err(err).Msg("failed to open database connection")
		return nil, fmt.Errorf("open database: %w", err)
	}

	pool.SetMaxOpenConns(10)
	pool.SetMaxIdleConns(5)
	pool.SetConnMaxLifetime(5 * time.Minute)

	pingCtx, cancel := context.WithTimeout(ctx, 5*time.Second)
	defer cancel()

	if err := pool.PingContext(pingCtx); err != nil {
		logger.Error().Str("id", correlationID).Err(err).Msg("failed to ping database")
		pool.Close()
		return nil, fmt.Errorf("ping database: %w", err)
	}

	logger.Info().Str("id", correlationID).Str("host", cfg.DBHost).Int("port", cfg.DBPort).Msg("database connection established")

	return &DB{pool: pool, logger: logger}, nil
}

func (d *DB) Pool() *sql.DB {
	return d.pool
}

func (d *DB) Close() error {
	d.logger.Info().Str("id", correlationID).Msg("closing database connection")
	return d.pool.Close()
}

func (d *DB) QueryContext(ctx context.Context, query string, args ...any) (*sql.Rows, error) {
	start := time.Now()
	rows, err := d.pool.QueryContext(ctx, query, args...)
	elapsed := time.Since(start)

	if err != nil {
		d.logger.Error().Str("id", correlationID).Err(err).Dur("elapsed", elapsed).Msg("query failed")
		return nil, err
	}

	d.logger.Debug().Str("id", correlationID).Dur("elapsed", elapsed).Msg("query executed")
	return rows, nil
}

func (d *DB) QueryRowContext(ctx context.Context, query string, args ...any) *sql.Row {
	return d.pool.QueryRowContext(ctx, query, args...)
}
