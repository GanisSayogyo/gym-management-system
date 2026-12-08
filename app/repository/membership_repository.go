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

type MembershipRepository interface {
	FindAll(ctx context.Context) ([]model.Membership, error)
	FindByID(ctx context.Context, id string) (model.Membership, error)
	FindByMemberID(ctx context.Context, memberID string) ([]model.Membership, error)
	// HasActiveMembership uses the calendar date in checkInDate's location.
	HasActiveMembership(ctx context.Context, memberID string, checkInDate time.Time, includeEndDate bool) (bool, error)
	Create(ctx context.Context, membership model.Membership) (model.Membership, error)
	Update(ctx context.Context, membership model.Membership) (model.Membership, error)
	Delete(ctx context.Context, id string) error
}

type membershipPostgresRepository struct {
	db DBTX
}

func NewMembershipRepository(db DBTX) MembershipRepository {
	return &membershipPostgresRepository{db: db}
}

func (r *membershipPostgresRepository) FindAll(ctx context.Context) ([]model.Membership, error) {
	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, plan_id, start_date, end_date, status, created_at, updated_at
		FROM memberships
		ORDER BY created_at, id`)

	if err != nil {
		return nil, wrapError("list memberships", err)
	}

	defer rows.Close()

	memberships := make([]model.Membership, 0)

	for rows.Next() {
		membership, err := scanMembership(rows)

		if err != nil {
			return nil, wrapError("scan membership", err)
		}

		memberships = append(memberships, membership)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate memberships", err)
	}

	return memberships, nil
}

func (r *membershipPostgresRepository) FindByID(ctx context.Context, id string) (model.Membership, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.Membership{}, err
	}

	membership, err := scanMembership(r.db.QueryRow(ctx, `
		SELECT id, member_id, plan_id, start_date, end_date, status, created_at, updated_at
		FROM memberships
		WHERE id = $1`, uuidID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Membership{}, ErrNotFound
	}
	if err != nil {
		return model.Membership{}, wrapError("find membership by id", err)
	}

	return membership, nil
}

func (r *membershipPostgresRepository) FindByMemberID(ctx context.Context, memberID string) ([]model.Membership, error) {
	uuidMemberID, err := parseUUID(memberID)
	if err != nil {
		return nil, err
	}

	rows, err := r.db.Query(ctx, `
		SELECT id, member_id, plan_id, start_date, end_date, status, created_at, updated_at
		FROM memberships
		WHERE member_id = $1
		ORDER BY start_date DESC, created_at DESC, id`, uuidMemberID)

	if err != nil {
		return nil, wrapError("list memberships by member", err)
	}

	defer rows.Close()

	memberships := make([]model.Membership, 0)

	for rows.Next() {
		membership, err := scanMembership(rows)

		if err != nil {
			return nil, wrapError("scan membership", err)
		}

		memberships = append(memberships, membership)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate memberships", err)
	}

	return memberships, nil
}

func (r *membershipPostgresRepository) HasActiveMembership(ctx context.Context, memberID string, checkInDate time.Time, includeEndDate bool) (bool, error) {
	uuidMemberID, err := parseUUID(memberID)
	if err != nil {
		return false, err
	}

	date := pgtype.Date{Time: checkInDate, Valid: true}
	var active bool
	err = r.db.QueryRow(ctx, `
		SELECT EXISTS (
			SELECT 1
			FROM memberships
			WHERE member_id = $1
				AND status = 'active'
				AND start_date <= $2
				AND (end_date > $2 OR ($3 AND end_date = $2))
		)`, uuidMemberID, date, includeEndDate).Scan(&active)
	if err != nil {
		return false, wrapError("check active membership by member", err)
	}

	return active, nil
}

func (r *membershipPostgresRepository) Create(ctx context.Context, membership model.Membership) (model.Membership, error) {
	uuidMemberID, err := parseUUID(membership.MemberID)
	if err != nil {
		return model.Membership{}, err
	}
	uuidPlanID, err := parseUUID(membership.PlanID)
	if err != nil {
		return model.Membership{}, err
	}

	created, err := scanMembership(r.db.QueryRow(ctx, `
		INSERT INTO memberships (member_id, plan_id, start_date, end_date, status)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, member_id, plan_id, start_date, end_date, status, created_at, updated_at`,
		uuidMemberID,
		uuidPlanID,
		membership.StartDate,
		membership.EndDate,
		membership.Status,
	))

	if err != nil {
		return model.Membership{}, wrapError("create membership", err)
	}

	return created, nil
}

func (r *membershipPostgresRepository) Update(ctx context.Context, membership model.Membership) (model.Membership, error) {
	uuidID, err := parseUUID(membership.ID)
	if err != nil {
		return model.Membership{}, err
	}
	uuidMemberID, err := parseUUID(membership.MemberID)
	if err != nil {
		return model.Membership{}, err
	}
	uuidPlanID, err := parseUUID(membership.PlanID)
	if err != nil {
		return model.Membership{}, err
	}

	updated, err := scanMembership(r.db.QueryRow(ctx, `
		UPDATE memberships
		SET member_id = $2, plan_id = $3, start_date = $4, end_date = $5, status = $6, updated_at = NOW()
		WHERE id = $1
		RETURNING id, member_id, plan_id, start_date, end_date, status, created_at, updated_at`,
		uuidID,
		uuidMemberID,
		uuidPlanID,
		membership.StartDate,
		membership.EndDate,
		membership.Status,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Membership{}, ErrNotFound
	}
	if err != nil {
		return model.Membership{}, wrapError("update membership", err)
	}

	return updated, nil
}

func (r *membershipPostgresRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.db.Exec(ctx, `DELETE FROM memberships WHERE id = $1`, uuidID)

	if err != nil {
		return wrapError("delete membership", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanMembership(row pgx.Row) (model.Membership, error) {
	var membership model.Membership

	err := row.Scan(
		&membership.ID,
		&membership.MemberID,
		&membership.PlanID,
		&membership.StartDate,
		&membership.EndDate,
		&membership.Status,
		&membership.CreatedAt,
		&membership.UpdatedAt,
	)

	if err != nil {
		return model.Membership{}, fmt.Errorf("scan membership: %w", err)
	}

	return membership, nil
}
