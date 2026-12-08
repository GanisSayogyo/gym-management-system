package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type MemberRepository interface {
	FindAll(ctx context.Context) ([]model.Member, error)
	FindByID(ctx context.Context, id string) (model.Member, error)
	Create(ctx context.Context, member model.Member) (model.Member, error)
	Update(ctx context.Context, member model.Member) (model.Member, error)
	Patch(ctx context.Context, id string, changes model.PatchMemberRequest) (model.Member, error)
	Delete(ctx context.Context, id string) error
}

type memberPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewMemberRepository(pool *pgxpool.Pool) MemberRepository {
	return &memberPostgresRepository{pool: pool}
}

func (r *memberPostgresRepository) FindAll(ctx context.Context) ([]model.Member, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, name, email, phone, address, created_at, updated_at
		FROM members
		ORDER BY created_at, id`)

	if err != nil {
		return nil, wrapError("list members", err)
	}

	defer rows.Close()

	members := make([]model.Member, 0)

	for rows.Next() {
		var member model.Member

		if err := rows.Scan(
			&member.ID,
			&member.Name,
			&member.Email,
			&member.Phone,
			&member.Address,
			&member.CreatedAt,
			&member.UpdatedAt,
		); err != nil {
			return nil, wrapError("scan member", err)
		}

		members = append(members, member)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate members", err)
	}

	return members, nil
}

func (r *memberPostgresRepository) FindByID(ctx context.Context, id string) (model.Member, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.Member{}, err
	}

	member, err := scanMember(r.pool.QueryRow(ctx, `
		SELECT id, name, email, phone, address, created_at, updated_at
		FROM members
		WHERE id = $1`, uuidID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Member{}, ErrNotFound
	}
	if err != nil {
		return model.Member{}, wrapError("find member by id", err)
	}

	return member, nil
}

func (r *memberPostgresRepository) Create(ctx context.Context, member model.Member) (model.Member, error) {
	created, err := scanMember(r.pool.QueryRow(ctx, `
		INSERT INTO members (name, email, phone, address)
		VALUES ($1, $2, $3, $4)
		RETURNING id, name, email, phone, address, created_at, updated_at`,
		member.Name,
		member.Email,
		member.Phone,
		member.Address,
	))

	if err != nil {
		return model.Member{}, wrapError("create member", err)
	}

	return created, nil
}

func (r *memberPostgresRepository) Update(ctx context.Context, member model.Member) (model.Member, error) {
	uuidID, err := parseUUID(member.ID)
	if err != nil {
		return model.Member{}, err
	}

	updated, err := scanMember(r.pool.QueryRow(ctx, `
		UPDATE members
		SET name = $2, email = $3, phone = $4, address = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, phone, address, created_at, updated_at`,
		uuidID,
		member.Name,
		member.Email,
		member.Phone,
		member.Address,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.Member{}, ErrNotFound
	}
	if err != nil {
		return model.Member{}, wrapError("update member", err)
	}

	return updated, nil
}

func (r *memberPostgresRepository) Patch(ctx context.Context, id string, changes model.PatchMemberRequest) (model.Member, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.Member{}, err
	}

	member, err := scanMember(r.pool.QueryRow(ctx, `
		UPDATE members
		SET name = CASE WHEN $2 THEN $3 ELSE name END,
			email = CASE WHEN $4 THEN $5 ELSE email END,
			phone = CASE WHEN $6 THEN $7 ELSE phone END,
			address = CASE WHEN $8 THEN $9 ELSE address END,
			updated_at = NOW()
		WHERE id = $1
		RETURNING id, name, email, phone, address, created_at, updated_at`,
		uuidID, changes.Name.Present, changes.Name.Value, changes.Email.Present, changes.Email.Value,
		changes.Phone.Present, changes.Phone.Value, changes.Address.Present, changes.Address.Value))
	if errors.Is(err, pgx.ErrNoRows) {
		return model.Member{}, ErrNotFound
	}
	if err != nil {
		return model.Member{}, wrapError("patch member", err)
	}

	return member, nil
}

func (r *memberPostgresRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.pool.Exec(ctx, `DELETE FROM members WHERE id = $1`, uuidID)

	if err != nil {
		return wrapError("delete member", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanMember(row pgx.Row) (model.Member, error) {
	var member model.Member

	err := row.Scan(
		&member.ID,
		&member.Name,
		&member.Email,
		&member.Phone,
		&member.Address,
		&member.CreatedAt,
		&member.UpdatedAt,
	)

	if err != nil {
		return model.Member{}, fmt.Errorf("scan member: %w", err)
	}

	return member, nil
}
