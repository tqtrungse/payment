package sql

import (
	"context"
	"database/sql"
	"fmt"
	"log"
	"strings"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/jackc/pgx/v5/stdlib"
)

type PgConfig struct {
	// MinIdleConns sets the minimum number of idle connections that the pgx pool keeps open.
	// The pool can go below this value after a connection closes.
	//
	// Default: 0
	MinIdleConns int32

	// HealthCheckInterval sets the time between health checks of idle connections in the pgx pool.
	//
	// Default: 1 minute
	HealthCheckInterval time.Duration

	// ConnLifetimeJitter sets the random time that the pgx pool adds to ConnMaxLifetime.
	// It prevents the pool from closing all connections at the same time.
	//
	// Default: 0
	ConnLifetimeJitter time.Duration
}

func (c *PgConfig) applyDefault(maxOpenConns int32) {
	if c.MinIdleConns < 0 {
		c.MinIdleConns = 0
	}
	if c.MinIdleConns > maxOpenConns {
		c.MinIdleConns = maxOpenConns
	}
	if c.HealthCheckInterval <= 0 {
		c.HealthCheckInterval = time.Minute
	}
	if c.ConnLifetimeJitter < 0 {
		c.ConnLifetimeJitter = 0
	}
}

// NewPg creates a PostgreSQL connection pool and a database/sql handle.
// The DSN must not contain pool parameters (parameters with the "pool_" prefix).
// NewPg returns an error when the DSN contains such a parameter.
// Use Config and Config.Pg to set the pool options.
// The caller must call closeFn to release the SQL handle and the pool.
func NewPg(ctx context.Context, dsn string, pConf Config) (db *sql.DB, closeFn func(), err error) {
	err = validatePostgresDSN(dsn)
	if err != nil {
		return nil, nil, err
	}

	conf, err := pgxpool.ParseConfig(dsn)
	if err != nil {
		return nil, nil, fmt.Errorf("parse postgres config: %w", err)
	}

	pConf.ApplyDefaults()
	if pConf.Pg != nil {
		conf.MinIdleConns = pConf.Pg.MinIdleConns
		conf.HealthCheckPeriod = pConf.Pg.HealthCheckInterval
		conf.MaxConnLifetimeJitter = pConf.Pg.ConnLifetimeJitter
	}
	conf.MaxConns = pConf.MaxOpenConns
	conf.MaxConnLifetime = pConf.ConnMaxLifetime
	conf.MaxConnIdleTime = pConf.ConnMaxIdleTime
	conf.ConnConfig.ConnectTimeout = pConf.ConnectTimeout

	pool, err := pgxpool.NewWithConfig(ctx, conf)
	if err != nil {
		return nil, nil, fmt.Errorf("create postgres pool: %w", err)
	}

	pingCtx, cancel := context.WithTimeout(ctx, pConf.ConnectTimeout+3*time.Second)
	defer cancel()

	if err = pool.Ping(pingCtx); err != nil {
		pool.Close()
		return nil, nil, fmt.Errorf("ping postgres: %w", err)
	}

	// The pgx pool manages the connections. The database/sql pool must not keep idle connections.
	db = stdlib.OpenDBFromPool(pool)

	closeFn = func() {
		closeErr := db.Close()
		if closeErr != nil {
			log.Printf("failed to close database connection: %s", closeErr.Error())
		}
		pool.Close()
	}
	return db, closeFn, nil
}

// validatePostgresDSN returns an error when the DSN contains a pool parameter.
func validatePostgresDSN(dsn string) error {
	connConfig, err := pgconn.ParseConfig(dsn)
	if err != nil {
		return fmt.Errorf("parse postgres config: %w", err)
	}
	for name := range connConfig.RuntimeParams {
		if strings.HasPrefix(name, "pool_") {
			return fmt.Errorf("postgres DSN must not set pool parameter %q: set it in Config or Config.Pg", name)
		}
	}
	return nil
}
