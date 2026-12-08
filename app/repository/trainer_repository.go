package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TrainerRepository interface {
	FindAll(ctx context.Context) ([]model.Trainer, error)
	FindByID(ctx context.Context, id string) (model.Trainer, error)
	FindByUserID(ctx context.Context, userID string) (model.Trainer, error)
	Create(ctx context.Context, trainer model.Trainer) (model.Trainer, error)
	Update(ctx context.Context, trainer model.Trainer) (model.Trainer, error)
	Delete(ctx context.Context, id string) error
}

type trainerPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewTrainerRepository(pool *pgxpool.Pool) TrainerRepository {
	return &trainerPostgresRepository{pool: pool}
}

func (r *trainerPostgresRepository) FindAll(ctx context.Context) ([]model.Trainer, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, user_id, specialization, phone, created_at, updated_at
		FROM trainers
		ORDER BY created_at, id`)

	if err != nil {
		return nil, wrapError("list trainers", err)
	}

	defer rows.Close()

	trainers := make([]model.Trainer, 0)

	for rows.Next() {
		trainer, err := scanTrainer(rows)

		if err != nil {
			return nil, wrapError("scan trainer", err)
		}

		trainers = append(trainers, trainer)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate trainers", err)
	}

	return trainers, nil
}

func (r *trainerPostgresRepository) FindByID(ctx context.Context, id string) (model.Trainer, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.Trainer{}, err
	}

	trainer, err := scanTrainer(r.pool.QueryRow(ctx, `
		SELECT id, user_id, specialization, phone, created_at, updated_at
		FROM trainers
		WHERE id = $1`, uuidID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Trainer{}, ErrNotFound
	}
	if err != nil {
		return model.Trainer{}, wrapError("find trainer by id", err)
	}

	return trainer, nil
}

func (r *trainerPostgresRepository) FindByUserID(ctx context.Context, userID string) (model.Trainer, error) {
	uuidUserID, err := parseUUID(userID)
	if err != nil {
		return model.Trainer{}, err
	}

	trainer, err := scanTrainer(r.pool.QueryRow(ctx, `
		SELECT id, user_id, specialization, phone, created_at, updated_at
		FROM trainers
		WHERE user_id = $1`, uuidUserID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Trainer{}, ErrNotFound
	}
	if err != nil {
		return model.Trainer{}, wrapError("find trainer by user", err)
	}

	return trainer, nil
}

func (r *trainerPostgresRepository) Create(ctx context.Context, trainer model.Trainer) (model.Trainer, error) {
	uuidUserID, err := parseUUID(trainer.UserID)
	if err != nil {
		return model.Trainer{}, err
	}

	created, err := scanTrainer(r.pool.QueryRow(ctx, `
		INSERT INTO trainers (user_id, specialization, phone)
		VALUES ($1, $2, $3)
		RETURNING id, user_id, specialization, phone, created_at, updated_at`,
		uuidUserID,
		trainer.Specialization,
		trainer.Phone,
	))

	if err != nil {
		return model.Trainer{}, wrapError("create trainer", err)
	}

	return created, nil
}

func (r *trainerPostgresRepository) Update(ctx context.Context, trainer model.Trainer) (model.Trainer, error) {
	uuidID, err := parseUUID(trainer.ID)
	if err != nil {
		return model.Trainer{}, err
	}
	uuidUserID, err := parseUUID(trainer.UserID)
	if err != nil {
		return model.Trainer{}, err
	}

	updated, err := scanTrainer(r.pool.QueryRow(ctx, `
		UPDATE trainers
		SET user_id = $2, specialization = $3, phone = $4, updated_at = NOW()
		WHERE id = $1
		RETURNING id, user_id, specialization, phone, created_at, updated_at`,
		uuidID,
		uuidUserID,
		trainer.Specialization,
		trainer.Phone,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Trainer{}, ErrNotFound
	}
	if err != nil {
		return model.Trainer{}, wrapError("update trainer", err)
	}

	return updated, nil
}

func (r *trainerPostgresRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.pool.Exec(ctx, `DELETE FROM trainers WHERE id = $1`, uuidID)

	if err != nil {
		return wrapError("delete trainer", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanTrainer(row pgx.Row) (model.Trainer, error) {
	var trainer model.Trainer

	err := row.Scan(
		&trainer.ID,
		&trainer.UserID,
		&trainer.Specialization,
		&trainer.Phone,
		&trainer.CreatedAt,
		&trainer.UpdatedAt,
	)

	if err != nil {
		return model.Trainer{}, fmt.Errorf("scan trainer: %w", err)
	}

	return trainer, nil
}
