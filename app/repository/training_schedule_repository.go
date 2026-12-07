package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type TrainingScheduleRepository interface {
	FindAll(ctx context.Context) ([]model.TrainingSchedule, error)
	FindByID(ctx context.Context, id string) (model.TrainingSchedule, error)
	FindByMemberID(ctx context.Context, memberID string) ([]model.TrainingSchedule, error)
	FindByTrainerID(ctx context.Context, trainerID string) ([]model.TrainingSchedule, error)
	Create(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error)
	Update(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error)
	Delete(ctx context.Context, id string) error
}

type trainingSchedulePostgresRepository struct {
	pool *pgxpool.Pool
}

func NewTrainingScheduleRepository(pool *pgxpool.Pool) TrainingScheduleRepository {
	return &trainingSchedulePostgresRepository{pool: pool}
}

func (r *trainingSchedulePostgresRepository) FindAll(ctx context.Context) ([]model.TrainingSchedule, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at
		FROM training_schedules
		ORDER BY start_at, id`)

	if err != nil {
		return nil, wrapError("list training schedules", err)
	}

	defer rows.Close()

	schedules := make([]model.TrainingSchedule, 0)

	for rows.Next() {
		schedule, err := scanTrainingSchedule(rows)

		if err != nil {
			return nil, wrapError("scan training schedule", err)
		}

		schedules = append(schedules, schedule)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate training schedules", err)
	}

	return schedules, nil
}

func (r *trainingSchedulePostgresRepository) FindByID(ctx context.Context, id string) (model.TrainingSchedule, error) {
	schedule, err := scanTrainingSchedule(r.pool.QueryRow(ctx, `
		SELECT id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at
		FROM training_schedules
		WHERE id = $1`, id))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.TrainingSchedule{}, ErrNotFound
	}
	if err != nil {
		return model.TrainingSchedule{}, wrapError("find training schedule by id", err)
	}

	return schedule, nil
}

func (r *trainingSchedulePostgresRepository) FindByMemberID(ctx context.Context, memberID string) ([]model.TrainingSchedule, error) {
	return r.findByForeignID(ctx, "member_id", memberID, "list training schedules by member")
}

func (r *trainingSchedulePostgresRepository) FindByTrainerID(ctx context.Context, trainerID string) ([]model.TrainingSchedule, error) {
	return r.findByForeignID(ctx, "trainer_id", trainerID, "list training schedules by trainer")
}

func (r *trainingSchedulePostgresRepository) findByForeignID(ctx context.Context, column, id, operation string) ([]model.TrainingSchedule, error) {
	query := fmt.Sprintf(`
		SELECT id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at
		FROM training_schedules
		WHERE %s = $1
		ORDER BY start_at, id`, column)

	rows, err := r.pool.Query(ctx, query, id)

	if err != nil {
		return nil, wrapError(operation, err)
	}

	defer rows.Close()

	schedules := make([]model.TrainingSchedule, 0)

	for rows.Next() {
		schedule, err := scanTrainingSchedule(rows)

		if err != nil {
			return nil, wrapError("scan training schedule", err)
		}

		schedules = append(schedules, schedule)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate training schedules", err)
	}

	return schedules, nil
}

func (r *trainingSchedulePostgresRepository) Create(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error) {
	created, err := scanTrainingSchedule(r.pool.QueryRow(ctx, `
		INSERT INTO training_schedules (member_id, trainer_id, start_at, end_at, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at`,
		schedule.MemberID,
		schedule.TrainerID,
		schedule.StartAt,
		schedule.EndAt,
		schedule.Status,
		schedule.Notes,
	))

	if err != nil {
		return model.TrainingSchedule{}, wrapError("create training schedule", err)
	}

	return created, nil
}

func (r *trainingSchedulePostgresRepository) Update(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error) {
	updated, err := scanTrainingSchedule(r.pool.QueryRow(ctx, `
		UPDATE training_schedules
		SET member_id = $2, trainer_id = $3, start_at = $4, end_at = $5, status = $6, notes = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at`,
		schedule.ID,
		schedule.MemberID,
		schedule.TrainerID,
		schedule.StartAt,
		schedule.EndAt,
		schedule.Status,
		schedule.Notes,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.TrainingSchedule{}, ErrNotFound
	}
	if err != nil {
		return model.TrainingSchedule{}, wrapError("update training schedule", err)
	}

	return updated, nil
}

func (r *trainingSchedulePostgresRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM training_schedules WHERE id = $1`, id)

	if err != nil {
		return wrapError("delete training schedule", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanTrainingSchedule(row pgx.Row) (model.TrainingSchedule, error) {
	var schedule model.TrainingSchedule

	err := row.Scan(
		&schedule.ID,
		&schedule.MemberID,
		&schedule.TrainerID,
		&schedule.StartAt,
		&schedule.EndAt,
		&schedule.Status,
		&schedule.Notes,
		&schedule.CreatedAt,
		&schedule.UpdatedAt,
	)

	if err != nil {
		return model.TrainingSchedule{}, fmt.Errorf("scan training schedule: %w", err)
	}

	return schedule, nil
}
