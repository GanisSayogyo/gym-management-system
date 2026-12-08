package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MembershipPlanRepository interface {
	FindAll(ctx context.Context) ([]model.MembershipPlan, error)
	FindByID(ctx context.Context, id string) (model.MembershipPlan, error)
	Create(ctx context.Context, plan model.MembershipPlan) (model.MembershipPlan, error)
	Update(ctx context.Context, plan model.MembershipPlan) (model.MembershipPlan, error)
	Delete(ctx context.Context, id string) error
}

type membershipPlanPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewMembershipPlanRepository(pool *pgxpool.Pool) MembershipPlanRepository {
	return &membershipPlanPostgresRepository{pool: pool}
}

func (r *membershipPlanPostgresRepository) FindAll(ctx context.Context) ([]model.MembershipPlan, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, price, duration_days, description, is_active, created_at, updated_at
		FROM membership_plans
		ORDER BY created_at, id`)

	if err != nil {
		return nil, wrapError("list membership plans", err)
	}

	defer rows.Close()

	plans := make([]model.MembershipPlan, 0)

	for rows.Next() {
		var plan model.MembershipPlan

		if err := rows.Scan(
			&plan.ID,
			&plan.Name,
			&plan.Price,
			&plan.DurationDays,
			&plan.Description,
			&plan.IsActive,
			&plan.CreatedAt,
			&plan.UpdatedAt,
		); err != nil {
			return nil, wrapError("scan membership plan", err)
		}

		plans = append(plans, plan)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate membership plans", err)
	}

	return plans, nil
}

func (r *membershipPlanPostgresRepository) FindByID(ctx context.Context, id string) (model.MembershipPlan, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.MembershipPlan{}, err
	}

	plan, err := scanMembershipPlan(r.pool.QueryRow(ctx, `
		SELECT id, name, price, duration_days, description, is_active, created_at, updated_at
		FROM membership_plans
		WHERE id = $1`, uuidID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.MembershipPlan{}, ErrNotFound
	}
	if err != nil {
		return model.MembershipPlan{}, wrapError("find membership plan by id", err)
	}

	return plan, nil
}

func (r *membershipPlanPostgresRepository) Create(ctx context.Context, plan model.MembershipPlan) (model.MembershipPlan, error) {
	created, err := scanMembershipPlan(r.pool.QueryRow(ctx, `
		INSERT INTO membership_plans (name, price, duration_days, description, is_active)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, name, price, duration_days, description, is_active, created_at, updated_at`,
		plan.Name,
		plan.Price,
		plan.DurationDays,
		plan.Description,
		plan.IsActive,
	))

	if err != nil {
		return model.MembershipPlan{}, wrapError("create membership plan", err)
	}

	return created, nil
}

func (r *membershipPlanPostgresRepository) Update(ctx context.Context, plan model.MembershipPlan) (model.MembershipPlan, error) {
	uuidID, err := parseUUID(plan.ID)
	if err != nil {
		return model.MembershipPlan{}, err
	}

	updated, err := scanMembershipPlan(r.pool.QueryRow(ctx, `
		UPDATE membership_plans
		SET name = $2, price = $3, duration_days = $4, description = $5, is_active = $6, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, price, duration_days, description, is_active, created_at, updated_at`,
		uuidID,
		plan.Name,
		plan.Price,
		plan.DurationDays,
		plan.Description,
		plan.IsActive,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.MembershipPlan{}, ErrNotFound
	}
	if err != nil {
		return model.MembershipPlan{}, wrapError("update membership plan", err)
	}

	return updated, nil
}

func (r *membershipPlanPostgresRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.pool.Exec(ctx, `DELETE FROM membership_plans WHERE id = $1`, uuidID)

	if err != nil {
		return wrapError("delete membership plan", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanMembershipPlan(row pgx.Row) (model.MembershipPlan, error) {
	var plan model.MembershipPlan

	err := row.Scan(
		&plan.ID,
		&plan.Name,
		&plan.Price,
		&plan.DurationDays,
		&plan.Description,
		&plan.IsActive,
		&plan.CreatedAt,
		&plan.UpdatedAt,
	)

	if err != nil {
		return model.MembershipPlan{}, fmt.Errorf("scan membership plan: %w", err)
	}

	return plan, nil
}
