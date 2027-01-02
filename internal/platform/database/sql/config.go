package sql

import (
	"runtime"
	"time"

	"github.com/tqtrungse/payment/internal/platform/config"
	liberr "github.com/tqtrungse/payment/internal/platform/error"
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

// Load reads the pool settings from loader. An absent key leaves the field
// zero, so ApplyDefaults applies the default value.
func (c *Config) Load(loader config.Loader) error {
	if loader == nil {
		return liberr.ErrConfigLoaderRequired
	}

	var err error

	if c.MaxOpenConns, err = loader.GetInt32("POSTGRES_MAX_OPEN_CONNS"); err != nil {
		return err
	}
	if c.ConnMaxLifetime, err = loader.GetDuration("POSTGRES_CONN_MAX_LIFETIME"); err != nil {
		return err
	}
	if c.ConnMaxIdleTime, err = loader.GetDuration("POSTGRES_CONN_MAX_IDLE_TIME"); err != nil {
		return err
	}
	if c.ConnectTimeout, err = loader.GetDuration("POSTGRES_CONNECT_TIMEOUT"); err != nil {
		return err
	}

	if c.Pg == nil {
		c.Pg = &PgConfig{}
	}
	if err = c.Pg.Load(loader); err != nil {
		return err
	}
	return nil
}

// Load reads the Postgres options that do not have a database/sql equivalent.
func (c *PgConfig) Load(loader config.Loader) error {
	if loader == nil {
		return liberr.ErrConfigLoaderRequired
	}

	var err error

	if c.MinIdleConns, err = loader.GetInt32("POSTGRES_MIN_IDLE_CONNS"); err != nil {
		return err
	}
	if c.HealthCheckInterval, err = loader.GetDuration("POSTGRES_HEALTH_CHECK_INTERVAL"); err != nil {
		return err
	}
	if c.ConnLifetimeJitter, err = loader.GetDuration("POSTGRES_CONN_LIFETIME_JITTER"); err != nil {
		return err
	}
	return nil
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
