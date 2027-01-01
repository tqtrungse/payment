// Package mocks provides fake database/sql driver types for tests.
//
// Connector opens Conn handles that support Begin/Commit/Rollback without a
// real database. It is meant for usecases that only need a *sql.Tx to be
// present in the context, not for running SQL.
package mocks

import (
	"context"
	"database/sql/driver"
	"errors"
)

// Connector implements driver.Connector and can be passed to sql.OpenDB.
type Connector struct{}

var _ driver.Connector = Connector{}

func (Connector) Connect(context.Context) (driver.Conn, error) { return Conn{}, nil }
func (Connector) Driver() driver.Driver                        { return Driver{} }

// Driver implements driver.Driver.
type Driver struct{}

var _ driver.Driver = Driver{}

func (Driver) Open(string) (driver.Conn, error) { return Conn{}, nil }

// Conn implements driver.Conn.
type Conn struct{}

var _ driver.Conn = Conn{}

func (Conn) Prepare(string) (driver.Stmt, error) {
	return nil, errors.New("mocks.Conn: Prepare is not implemented")
}
func (Conn) Close() error              { return nil }
func (Conn) Begin() (driver.Tx, error) { return Tx{}, nil }

// Tx implements driver.Tx.
type Tx struct{}

var _ driver.Tx = Tx{}

func (Tx) Commit() error   { return nil }
func (Tx) Rollback() error { return nil }
