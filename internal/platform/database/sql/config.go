package sql

import (
	"runtime"
	"time"
)

type Config struct {
	// MaxOpenConns sets the maximum number of open connections to the database.
	// It also sets the maximum size of the pgx pool.
	//
	// Default: greater of 4 or runtime.NumCPU()
	MaxOpenConns int32

	// ConnMaxLifetime sets the maximum time that a connection stays open.
	// The pgx pool closes an expired connection when the connection returns to the pool.
	//
	// Default: 1 hour
	ConnMaxLifetime time.Duration

	// ConnMaxIdleTime sets the maximum time that a connection stays idle.
	// The pgx pool closes an idle connection after this time during a health check.
	//
	// Default: 30 minutes
	ConnMaxIdleTime time.Duration

	// ConnectTimeout sets the maximum time to open one connection to the database.
	// The pgx pool uses this value for each connection attempt.
	//
	// Default: 5 seconds
	ConnectTimeout time.Duration

	// Pg sets the Postgres options that do not have a database/sql equivalent.
	// If Pg is nil, NewPg does not change these options.
	//
	// Optional.
	Pg *PgConfig
}

// ApplyDefaults sets the default value for each zero or negative field.
// It also limits MinIdleConns to MaxOpenConns.
func (c *Config) ApplyDefaults() {
	if c.MaxOpenConns <= 0 {
		c.MaxOpenConns = int32(max(4, runtime.NumCPU()))
	}
	if c.ConnMaxLifetime <= 0 {
		c.ConnMaxLifetime = time.Hour
	}
	if c.ConnMaxIdleTime <= 0 {
		c.ConnMaxIdleTime = 30 * time.Minute
	}
	if c.ConnectTimeout <= 0 {
		c.ConnectTimeout = 5 * time.Second
	}
	if c.Pg != nil {
		c.Pg.applyDefault(c.MaxOpenConns)
	}
}
