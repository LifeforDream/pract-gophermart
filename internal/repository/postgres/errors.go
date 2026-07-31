package postgres

import (
	"errors"

	"github.com/LifeforDream/pract-gophermart/internal/repository"
	"github.com/jackc/pgerrcode"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
)

// mapUniqueViolation translates a Postgres unique-constraint violation into sentinel,
// leaving any other error (including nil) unchanged.
func mapUniqueViolation(err error, sentinel error) error {
	var pgErr *pgconn.PgError
	if errors.As(err, &pgErr) && pgErr.Code == pgerrcode.UniqueViolation {
		return sentinel
	}
	return err
}

// mapNoRows translates pgx.ErrNoRows into repository.ErrNotFound, leaving any
// other error (including nil) unchanged.
func mapNoRows(err error) error {
	if errors.Is(err, pgx.ErrNoRows) {
		return repository.ErrNotFound
	}
	return err
}
