package repository

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
)

func LockMembership(ctx context.Context, tx pgx.Tx, id string) error {
	return lockResource(ctx, tx, id, "SELECT 1 FROM memberships WHERE id = $1 FOR NO KEY UPDATE", "lock membership")
}

func LockTrainingSchedule(ctx context.Context, tx pgx.Tx, id string) error {
	return lockResource(ctx, tx, id, "SELECT 1 FROM training_schedules WHERE id = $1 FOR NO KEY UPDATE", "lock training schedule")
}

func lockResource(ctx context.Context, tx pgx.Tx, id, query, operation string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}
	var found int
	err = tx.QueryRow(ctx, query, uuidID).Scan(&found)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return wrapError(operation, err)
	}
	return nil
}
