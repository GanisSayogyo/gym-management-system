package repository

import (
	"context"
	"errors"
	"fmt"
	"time"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type AttendanceRepository interface {
	FindAll(ctx context.Context) ([]model.Attendance, error)
	FindByID(ctx context.Context, id string) (model.Attendance, error)
	FindByMemberID(ctx context.Context, memberID string) ([]model.Attendance, error)
	Create(ctx context.Context, attendance model.Attendance) (model.Attendance, error)
	CheckOut(ctx context.Context, id string, checkOut time.Time) (model.Attendance, error)
	Delete(ctx context.Context, id string) error
}

type attendancePostgresRepository struct {
	pool *pgxpool.Pool
}

func NewAttendanceRepository(pool *pgxpool.Pool) AttendanceRepository {
	return &attendancePostgresRepository{pool: pool}
}

func (r *attendancePostgresRepository) FindAll(ctx context.Context) ([]model.Attendance, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, member_id, check_in, check_out, created_at
		FROM attendances
		ORDER BY check_in DESC, id`)

	if err != nil {
		return nil, wrapError("list attendances", err)
	}

	defer rows.Close()

	attendances := make([]model.Attendance, 0)

	for rows.Next() {
		attendance, err := scanAttendance(rows)

		if err != nil {
			return nil, wrapError("scan attendance", err)
		}

		attendances = append(attendances, attendance)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate attendances", err)
	}

	return attendances, nil
}

func (r *attendancePostgresRepository) FindByID(ctx context.Context, id string) (model.Attendance, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.Attendance{}, err
	}

	attendance, err := scanAttendance(r.pool.QueryRow(ctx, `
		SELECT id, member_id, check_in, check_out, created_at
		FROM attendances
		WHERE id = $1`, uuidID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Attendance{}, ErrNotFound
	}
	if err != nil {
		return model.Attendance{}, wrapError("find attendance by id", err)
	}

	return attendance, nil
}

func (r *attendancePostgresRepository) FindByMemberID(ctx context.Context, memberID string) ([]model.Attendance, error) {
	uuidMemberID, err := parseUUID(memberID)
	if err != nil {
		return nil, err
	}

	rows, err := r.pool.Query(ctx, `
		SELECT id, member_id, check_in, check_out, created_at
		FROM attendances
		WHERE member_id = $1
		ORDER BY check_in DESC, id`, uuidMemberID)

	if err != nil {
		return nil, wrapError("list attendances by member", err)
	}

	defer rows.Close()

	attendances := make([]model.Attendance, 0)

	for rows.Next() {
		attendance, err := scanAttendance(rows)

		if err != nil {
			return nil, wrapError("scan attendance", err)
		}

		attendances = append(attendances, attendance)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate attendances", err)
	}

	return attendances, nil
}

func (r *attendancePostgresRepository) Create(ctx context.Context, attendance model.Attendance) (model.Attendance, error) {
	uuidMemberID, err := parseUUID(attendance.MemberID)
	if err != nil {
		return model.Attendance{}, err
	}

	created, err := scanAttendance(r.pool.QueryRow(ctx, `
		INSERT INTO attendances (member_id, check_in, check_out)
		VALUES ($1, $2, $3)
		RETURNING id, member_id, check_in, check_out, created_at`,
		uuidMemberID,
		attendance.CheckIn,
		attendance.CheckOut,
	))

	if err != nil {
		return model.Attendance{}, wrapError("create attendance", err)
	}

	return created, nil
}

func (r *attendancePostgresRepository) CheckOut(ctx context.Context, id string, checkOut time.Time) (model.Attendance, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.Attendance{}, err
	}

	attendance, err := scanAttendance(r.pool.QueryRow(ctx, `
		UPDATE attendances
		SET check_out = $2
		WHERE id = $1 AND check_out IS NULL
		RETURNING id, member_id, check_in, check_out, created_at`, uuidID, checkOut))

	if errors.Is(err, pgx.ErrNoRows) {
		if _, err := r.FindByID(ctx, id); err != nil {
			return model.Attendance{}, err
		}
		return model.Attendance{}, ErrAlreadyCheckedOut
	}
	if err != nil {
		return model.Attendance{}, wrapError("check out attendance", err)
	}

	return attendance, nil
}

func (r *attendancePostgresRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.pool.Exec(ctx, `DELETE FROM attendances WHERE id = $1`, uuidID)

	if err != nil {
		return wrapError("delete attendance", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanAttendance(row pgx.Row) (model.Attendance, error) {
	var attendance model.Attendance

	err := row.Scan(
		&attendance.ID,
		&attendance.MemberID,
		&attendance.CheckIn,
		&attendance.CheckOut,
		&attendance.CreatedAt,
	)

	if err != nil {
		return model.Attendance{}, fmt.Errorf("scan attendance: %w", err)
	}

	return attendance, nil
}
