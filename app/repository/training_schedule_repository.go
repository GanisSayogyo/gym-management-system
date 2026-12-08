package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgtype"
)

type TrainingScheduleRepository interface {
	FindAll(ctx context.Context) ([]model.TrainingSchedule, error)
	FindByID(ctx context.Context, id string) (model.TrainingSchedule, error)
	FindByMemberID(ctx context.Context, memberID string) ([]model.TrainingSchedule, error)
	FindByTrainerID(ctx context.Context, trainerID string) ([]model.TrainingSchedule, error)
	HasTrainerScheduleConflict(ctx context.Context, trainerID string, startAt, endAt time.Time, blockingStatuses []string, excludeScheduleID *string) (bool, error)
	Create(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error)
	Update(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error)
	Delete(ctx context.Context, id string) error
}

type trainingSchedulePostgresRepository struct {
	db DBTX
}

func NewTrainingScheduleRepository(db DBTX) TrainingScheduleRepository {
	return &trainingSchedulePostgresRepository{db: db}
}

// LockTrainerForScheduling serializes schedule writes for one trainer. Call it
// before checking for conflicts in the same Read Committed transaction.
func LockTrainerForScheduling(ctx context.Context, tx pgx.Tx, trainerID string) error {
	uuidTrainerID, err := parseUUID(trainerID)
	if err != nil {
		return err
	}

	var locked int
	err = tx.QueryRow(ctx, `
		SELECT 1
		FROM trainers
		WHERE id = $1
		FOR NO KEY UPDATE`, uuidTrainerID).Scan(&locked)
	if errors.Is(err, pgx.ErrNoRows) {
		return ErrNotFound
	}
	if err != nil {
		return wrapError("lock trainer for scheduling", err)
	}

	return nil
}

func (r *trainingSchedulePostgresRepository) FindAll(ctx context.Context) ([]model.TrainingSchedule, error) {
	rows, err := r.db.Query(ctx, `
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
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.TrainingSchedule{}, err
	}

	schedule, err := scanTrainingSchedule(r.db.QueryRow(ctx, `
		SELECT id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at
		FROM training_schedules
		WHERE id = $1`, uuidID))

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
	uuidID, err := parseUUID(id)
	if err != nil {
		return nil, err
	}

	query := fmt.Sprintf(`
		SELECT id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at
		FROM training_schedules
		WHERE %s = $1
		ORDER BY start_at, id`, column)

	rows, err := r.db.Query(ctx, query, uuidID)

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

func (r *trainingSchedulePostgresRepository) HasTrainerScheduleConflict(ctx context.Context, trainerID string, startAt, endAt time.Time, blockingStatuses []string, excludeScheduleID *string) (bool, error) {
	if !endAt.After(startAt) {
		return false, fmt.Errorf("%w: schedule end must follow start", ErrCheckViolation)
	}

	uuidTrainerID, err := parseUUID(trainerID)
	if err != nil {
		return false, err
	}
	var excludedID pgtype.UUID
	if excludeScheduleID != nil {
		excludedID, err = parseUUID(*excludeScheduleID)
		if err != nil {
			return false, err
		}
	}

	var conflict bool
	err = r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM training_schedules
			WHERE trainer_id = $1
				AND start_at < $3
				AND end_at > $2
				AND status = ANY($4::varchar[])
				AND ($5::uuid IS NULL OR id <> $5)
		)`, uuidTrainerID, startAt, endAt, blockingStatuses, excludedID).Scan(&conflict)
	if err != nil {
		return false, wrapError("check training schedule conflict", err)
	}

	return conflict, nil
}

func (r *trainingSchedulePostgresRepository) Create(ctx context.Context, schedule model.TrainingSchedule) (model.TrainingSchedule, error) {
	uuidMemberID, err := parseUUID(schedule.MemberID)
	if err != nil {
		return model.TrainingSchedule{}, err
	}
	uuidTrainerID, err := parseUUID(schedule.TrainerID)
	if err != nil {
		return model.TrainingSchedule{}, err
	}

	created, err := scanTrainingSchedule(r.db.QueryRow(ctx, `
		INSERT INTO training_schedules (member_id, trainer_id, start_at, end_at, status, notes)
		VALUES ($1, $2, $3, $4, $5, $6)
		RETURNING id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at`,
		uuidMemberID,
		uuidTrainerID,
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
	uuidID, err := parseUUID(schedule.ID)
	if err != nil {
		return model.TrainingSchedule{}, err
	}
	uuidMemberID, err := parseUUID(schedule.MemberID)
	if err != nil {
		return model.TrainingSchedule{}, err
	}
	uuidTrainerID, err := parseUUID(schedule.TrainerID)
	if err != nil {
		return model.TrainingSchedule{}, err
	}

	updated, err := scanTrainingSchedule(r.db.QueryRow(ctx, `
		UPDATE training_schedules
		SET member_id = $2, trainer_id = $3, start_at = $4, end_at = $5, status = $6, notes = $7, updated_at = NOW()
		WHERE id = $1
		RETURNING id, member_id, trainer_id, start_at, end_at, status, notes, created_at, updated_at`,
		uuidID,
		uuidMemberID,
		uuidTrainerID,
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
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.db.Exec(ctx, `DELETE FROM training_schedules WHERE id = $1`, uuidID)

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
