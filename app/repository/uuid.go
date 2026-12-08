package repository

import (
	"fmt"

	"github.com/jackc/pgx/v5/pgtype"
)

func parseUUID(id string) (pgtype.UUID, error) {
	if len(id) == 36 && (id[8] != '-' || id[13] != '-' || id[18] != '-' || id[23] != '-') {
		return pgtype.UUID{}, fmt.Errorf("%w: expected hyphens in standard positions", ErrInvalidID)
	}

	var uuid pgtype.UUID

	if err := uuid.Scan(id); err != nil {
		return pgtype.UUID{}, fmt.Errorf("%w: %w", ErrInvalidID, err)
	}

	return uuid, nil
}
