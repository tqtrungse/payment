package sql

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

const (
	emptyConstraintName    = ""
	pgCheckConstraintCode  = "23514"
	pgUniqueConstraintCode = "23505"
)

type Violation uint8

var Violations = struct {
	Unspecified Violation
	Check       Violation
	Unique      Violation
}{
	Unspecified: 0,
	Check:       1,
	Unique:      2,
}

func ParseViolationError(err error) (Violation, string, bool) {
	pgErr, ok := errors.AsType[*pgconn.PgError](err)
	if !ok {
		return Violations.Unspecified, emptyConstraintName, false
	}

	switch pgErr.Code {
	case pgCheckConstraintCode:
		return Violations.Check, pgErr.ConstraintName, true

	case pgUniqueConstraintCode:
		return Violations.Unique, pgErr.ConstraintName, true
	}
	return Violations.Unspecified, emptyConstraintName, false
}
