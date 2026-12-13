package repository

import (
	"errors"
	"fmt"

	"github.com/jackc/pgx/v5/pgconn"
)

var (
	ErrNotFound            = errors.New("data tidak ditemukan")
	ErrDuplicate           = errors.New("data sudah ada")
	ErrInvalidID           = errors.New("invalid UUID")
	ErrForeignKeyViolation = errors.New("relasi data tidak valid")
	ErrCheckViolation      = errors.New("data melanggar aturan tabel")
	ErrAlreadyCheckedOut   = errors.New("kehadiran sudah check-out")
)

func translateError(err error) error {
	var pgErr *pgconn.PgError

	if !errors.As(err, &pgErr) {
		return err
	}

	switch pgErr.Code {
	case "23505":
		return ErrDuplicate
	case "23503":
		return fmt.Errorf("%w: %w", ErrForeignKeyViolation, err)
	case "23514":
		return fmt.Errorf("%w: %w", ErrCheckViolation, err)
	default:
		return err
	}
}

func wrapError(operation string, err error) error {
	return fmt.Errorf("%s: %w", operation, translateError(err))
}
