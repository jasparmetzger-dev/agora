package database

import (
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
)

// Postgres error codes, https://www.postgresql.org/docs/16/errcodes-appendix.html
const (
	uniqueViolation     = "23505"
	foreignKeyViolation = "23503"
)

// IsDuplicate reports whether a value that must be unique is already in use.
func IsDuplicate(err error) bool { return hasCode(err, uniqueViolation) }

// IsMissingReference reports whether a row refers to one that doesn't exist.
func IsMissingReference(err error) bool { return hasCode(err, foreignKeyViolation) }

func hasCode(err error, code string) bool {
	var pgErr *pgconn.PgError
	return errors.As(err, &pgErr) && pgErr.Code == code
}
