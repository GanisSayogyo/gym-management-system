package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type PaymentRepository interface {
	FindAll(ctx context.Context) ([]model.Payment, error)
	FindByID(ctx context.Context, id string) (model.Payment, error)
	FindByMembershipID(ctx context.Context, membershipID string) (model.Payment, error)
	Create(ctx context.Context, payment model.Payment) (model.Payment, error)
	Update(ctx context.Context, payment model.Payment) (model.Payment, error)
	Delete(ctx context.Context, id string) error
}

type paymentPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewPaymentRepository(pool *pgxpool.Pool) PaymentRepository {
	return &paymentPostgresRepository{pool: pool}
}

func (r *paymentPostgresRepository) FindAll(ctx context.Context) ([]model.Payment, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, membership_id, amount, payment_method, status, paid_at, created_at
		FROM payments
		ORDER BY created_at, id`)

	if err != nil {
		return nil, wrapError("list payments", err)
	}

	defer rows.Close()

	payments := make([]model.Payment, 0)

	for rows.Next() {
		payment, err := scanPayment(rows)

		if err != nil {
			return nil, wrapError("scan payment", err)
		}

		payments = append(payments, payment)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate payments", err)
	}

	return payments, nil
}

func (r *paymentPostgresRepository) FindByID(ctx context.Context, id string) (model.Payment, error) {
	payment, err := scanPayment(r.pool.QueryRow(ctx, `
		SELECT id, membership_id, amount, payment_method, status, paid_at, created_at
		FROM payments
		WHERE id = $1`, id))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrNotFound
	}
	if err != nil {
		return model.Payment{}, wrapError("find payment by id", err)
	}

	return payment, nil
}

func (r *paymentPostgresRepository) FindByMembershipID(ctx context.Context, membershipID string) (model.Payment, error) {
	payment, err := scanPayment(r.pool.QueryRow(ctx, `
		SELECT id, membership_id, amount, payment_method, status, paid_at, created_at
		FROM payments
		WHERE membership_id = $1`, membershipID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrNotFound
	}
	if err != nil {
		return model.Payment{}, wrapError("find payment by membership", err)
	}

	return payment, nil
}

func (r *paymentPostgresRepository) Create(ctx context.Context, payment model.Payment) (model.Payment, error) {
	created, err := scanPayment(r.pool.QueryRow(ctx, `
		INSERT INTO payments (membership_id, amount, payment_method, status, paid_at)
		VALUES ($1, $2, $3, $4, $5)
		RETURNING id, membership_id, amount, payment_method, status, paid_at, created_at`,
		payment.MembershipID,
		payment.Amount,
		payment.PaymentMethod,
		payment.Status,
		payment.PaidAt,
	))

	if err != nil {
		return model.Payment{}, wrapError("create payment", err)
	}

	return created, nil
}

func (r *paymentPostgresRepository) Update(ctx context.Context, payment model.Payment) (model.Payment, error) {
	updated, err := scanPayment(r.pool.QueryRow(ctx, `
		UPDATE payments
		SET membership_id = $2, amount = $3, payment_method = $4, status = $5, paid_at = $6
		WHERE id = $1
		RETURNING id, membership_id, amount, payment_method, status, paid_at, created_at`,
		payment.ID,
		payment.MembershipID,
		payment.Amount,
		payment.PaymentMethod,
		payment.Status,
		payment.PaidAt,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Payment{}, ErrNotFound
	}
	if err != nil {
		return model.Payment{}, wrapError("update payment", err)
	}

	return updated, nil
}

func (r *paymentPostgresRepository) Delete(ctx context.Context, id string) error {
	result, err := r.pool.Exec(ctx, `DELETE FROM payments WHERE id = $1`, id)

	if err != nil {
		return wrapError("delete payment", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanPayment(row pgx.Row) (model.Payment, error) {
	var payment model.Payment

	err := row.Scan(
		&payment.ID,
		&payment.MembershipID,
		&payment.Amount,
		&payment.PaymentMethod,
		&payment.Status,
		&payment.PaidAt,
		&payment.CreatedAt,
	)

	if err != nil {
		return model.Payment{}, fmt.Errorf("scan payment: %w", err)
	}

	return payment, nil
}
