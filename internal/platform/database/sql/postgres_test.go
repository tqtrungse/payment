package sql

import (
	"runtime"
	"strings"
	"testing"
	"time"
)

func TestApplyDefaults(t *testing.T) {
	defaultMaxOpenConns := int32(max(4, runtime.NumCPU()))

	testCases := []struct {
		name   string
		config Config
		want   Config
		wantPg *PgConfig
	}{
		{
			name:   "zero config uses defaults",
			config: Config{},
			want: Config{
				MaxOpenConns:    defaultMaxOpenConns,
				ConnMaxLifetime: time.Hour,
				ConnMaxIdleTime: 30 * time.Minute,
				ConnectTimeout:  5 * time.Second,
			},
		},
		{
			name: "negative values use defaults",
			config: Config{
				MaxOpenConns:    0,
				ConnMaxLifetime: -time.Second,
				ConnMaxIdleTime: -time.Second,
				ConnectTimeout:  -time.Second,
			},
			want: Config{
				MaxOpenConns:    defaultMaxOpenConns,
				ConnMaxLifetime: time.Hour,
				ConnMaxIdleTime: 30 * time.Minute,
				ConnectTimeout:  5 * time.Second,
			},
		},
		{
			name: "min idle conns is clamped to max open conns",
			config: Config{
				MaxOpenConns: 4,
				Pg: &PgConfig{
					MinIdleConns: 10,
				},
			},
			want: Config{
				MaxOpenConns:    4,
				ConnMaxLifetime: time.Hour,
				ConnMaxIdleTime: 30 * time.Minute,
				ConnectTimeout:  5 * time.Second,
			},
			wantPg: &PgConfig{
				MinIdleConns:        4,
				HealthCheckInterval: time.Minute,
				ConnLifetimeJitter:  0,
			},
		},
		{
			name: "negative min idle conns is zero",
			config: Config{
				Pg: &PgConfig{
					MinIdleConns: -3,
				},
			},
			want: Config{
				MaxOpenConns:    defaultMaxOpenConns,
				ConnMaxLifetime: time.Hour,
				ConnMaxIdleTime: 30 * time.Minute,
				ConnectTimeout:  5 * time.Second,
			},
			wantPg: &PgConfig{
				MinIdleConns:        0,
				HealthCheckInterval: time.Minute,
				ConnLifetimeJitter:  0,
			},
		},
		{
			name: "pg config values stay",
			config: Config{
				MaxOpenConns: 10,
				Pg: &PgConfig{
					MinIdleConns:        5,
					HealthCheckInterval: 30 * time.Second,
					ConnLifetimeJitter:  time.Second,
				},
			},
			want: Config{
				MaxOpenConns:    10,
				ConnMaxLifetime: time.Hour,
				ConnMaxIdleTime: 30 * time.Minute,
				ConnectTimeout:  5 * time.Second,
			},
			wantPg: &PgConfig{
				MinIdleConns:        5,
				HealthCheckInterval: 30 * time.Second,
				ConnLifetimeJitter:  time.Second,
			},
		},
		{
			name: "negative pg values use defaults",
			config: Config{
				Pg: &PgConfig{
					HealthCheckInterval: -time.Second,
					ConnLifetimeJitter:  -time.Second,
				},
			},
			want: Config{
				MaxOpenConns:    defaultMaxOpenConns,
				ConnMaxLifetime: time.Hour,
				ConnMaxIdleTime: 30 * time.Minute,
				ConnectTimeout:  5 * time.Second,
			},
			wantPg: &PgConfig{
				MinIdleConns:        0,
				HealthCheckInterval: time.Minute,
				ConnLifetimeJitter:  0,
			},
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			config := testCase.config
			config.ApplyDefaults()

			if config.MaxOpenConns != testCase.want.MaxOpenConns {
				t.Errorf("MaxOpenConns = %d, want %d", config.MaxOpenConns, testCase.want.MaxOpenConns)
			}
			if config.ConnMaxLifetime != testCase.want.ConnMaxLifetime {
				t.Errorf("ConnMaxLifetime = %s, want %s", config.ConnMaxLifetime, testCase.want.ConnMaxLifetime)
			}
			if config.ConnMaxIdleTime != testCase.want.ConnMaxIdleTime {
				t.Errorf("ConnMaxIdleTime = %s, want %s", config.ConnMaxIdleTime, testCase.want.ConnMaxIdleTime)
			}
			if config.ConnectTimeout != testCase.want.ConnectTimeout {
				t.Errorf("ConnectTimeout = %s, want %s", config.ConnectTimeout, testCase.want.ConnectTimeout)
			}
			if testCase.wantPg == nil {
				if config.Pg != nil {
					t.Errorf("Pg = %+v, want nil", config.Pg)
				}
				return
			}
			if config.Pg == nil {
				t.Fatalf("Pg = nil, want %+v", testCase.wantPg)
			}
			if config.Pg.MinIdleConns != testCase.wantPg.MinIdleConns {
				t.Errorf("Pg.MinIdleConns = %d, want %d", config.Pg.MinIdleConns, testCase.wantPg.MinIdleConns)
			}
			if config.Pg.HealthCheckInterval != testCase.wantPg.HealthCheckInterval {
				t.Errorf("Pg.HealthCheckInterval = %s, want %s", config.Pg.HealthCheckInterval, testCase.wantPg.HealthCheckInterval)
			}
			if config.Pg.ConnLifetimeJitter != testCase.wantPg.ConnLifetimeJitter {
				t.Errorf("Pg.ConnLifetimeJitter = %s, want %s", config.Pg.ConnLifetimeJitter, testCase.wantPg.ConnLifetimeJitter)
			}
		})
	}
}

func TestValidatePostgresDSN(t *testing.T) {
	testCases := []struct {
		name    string
		dsn     string
		wantErr string
	}{
		{
			name: "url without pool params",
			dsn:  "postgres://user:pass@localhost:5432/wallet?sslmode=disable",
		},
		{
			name: "keyword without pool params",
			dsn:  "host=localhost port=5432 user=user dbname=wallet",
		},
		{
			name:    "url with pool_max_conns",
			dsn:     "postgres://user:pass@localhost:5432/wallet?pool_max_conns=50",
			wantErr: "pool_max_conns",
		},
		{
			name:    "url with pool_min_idle_conns",
			dsn:     "postgres://user:pass@localhost:5432/wallet?pool_min_idle_conns=5",
			wantErr: "pool_min_idle_conns",
		},
		{
			name:    "keyword with pool_max_conns",
			dsn:     "host=localhost port=5432 user=user dbname=wallet pool_max_conns=10",
			wantErr: "pool_max_conns",
		},
	}

	for _, testCase := range testCases {
		t.Run(testCase.name, func(t *testing.T) {
			err := validatePostgresDSN(testCase.dsn)
			if testCase.wantErr == "" {
				if err != nil {
					t.Fatalf("validatePostgresDSN() error = %v, want nil", err)
				}
				return
			}
			if err == nil {
				t.Fatalf("validatePostgresDSN() error = nil, want error with %q", testCase.wantErr)
			}
			if !strings.Contains(err.Error(), testCase.wantErr) {
				t.Fatalf("validatePostgresDSN() error = %q, want error with %q", err.Error(), testCase.wantErr)
			}
		})
	}
}
