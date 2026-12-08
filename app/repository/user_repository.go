package repository

import (
	"context"
	"errors"
	"fmt"

	"github.com/GanisSayogyo/gym-management-system/app/model"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
)

type UserRepository interface {
	FindAll(ctx context.Context) ([]model.User, error)
	FindByID(ctx context.Context, id string) (model.User, error)
	FindByUsername(ctx context.Context, username string) (model.User, error)
	Create(ctx context.Context, user model.User) (model.User, error)
	Update(ctx context.Context, user model.User) (model.User, error)
	Delete(ctx context.Context, id string) error
}

type userPostgresRepository struct {
	pool *pgxpool.Pool
}

func NewUserRepository(pool *pgxpool.Pool) UserRepository {
	return &userPostgresRepository{pool: pool}
}

func (r *userPostgresRepository) FindAll(ctx context.Context) ([]model.User, error) {
	rows, err := r.pool.Query(ctx, `
		SELECT id, username, full_name, password_hash, role, created_at, updated_at
		FROM users
		ORDER BY created_at, id`)

	if err != nil {
		return nil, wrapError("list users", err)
	}

	defer rows.Close()

	users := make([]model.User, 0)

	for rows.Next() {
		var user model.User

		if err := rows.Scan(
			&user.ID,
			&user.Username,
			&user.FullName,
			&user.PasswordHash,
			&user.Role,
			&user.CreatedAt,
			&user.UpdatedAt,
		); err != nil {
			return nil, wrapError("scan user", err)
		}

		users = append(users, user)
	}

	if err := rows.Err(); err != nil {
		return nil, wrapError("iterate users", err)
	}

	return users, nil
}

func (r *userPostgresRepository) FindByID(ctx context.Context, id string) (model.User, error) {
	uuidID, err := parseUUID(id)
	if err != nil {
		return model.User{}, err
	}

	user, err := scanUser(r.pool.QueryRow(ctx, `
		SELECT id, username, full_name, password_hash, role, created_at, updated_at
		FROM users
		WHERE id = $1`, uuidID))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, wrapError("find user by id", err)
	}

	return user, nil
}

func (r *userPostgresRepository) FindByUsername(ctx context.Context, username string) (model.User, error) {
	user, err := scanUser(r.pool.QueryRow(ctx, `
		SELECT id, username, full_name, password_hash, role, created_at, updated_at
		FROM users
		WHERE username = $1`, username))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, wrapError("find user by username", err)
	}

	return user, nil
}

func (r *userPostgresRepository) Create(ctx context.Context, user model.User) (model.User, error) {
	created, err := scanUser(r.pool.QueryRow(ctx, `
		INSERT INTO users (username, full_name, password_hash, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id, username, full_name, password_hash, role, created_at, updated_at`,
		user.Username,
		user.FullName,
		user.PasswordHash,
		user.Role,
	))

	if err != nil {
		return model.User{}, wrapError("create user", err)
	}

	return created, nil
}

func (r *userPostgresRepository) Update(ctx context.Context, user model.User) (model.User, error) {
	uuidID, err := parseUUID(user.ID)
	if err != nil {
		return model.User{}, err
	}

	updated, err := scanUser(r.pool.QueryRow(ctx, `
		UPDATE users
		SET username = $2, full_name = $3, password_hash = $4, role = $5, updated_at = NOW()
		WHERE id = $1
		RETURNING id, username, full_name, password_hash, role, created_at, updated_at`,
		uuidID,
		user.Username,
		user.FullName,
		user.PasswordHash,
		user.Role,
	))

	if errors.Is(err, pgx.ErrNoRows) {
		return model.User{}, ErrNotFound
	}
	if err != nil {
		return model.User{}, wrapError("update user", err)
	}

	return updated, nil
}

func (r *userPostgresRepository) Delete(ctx context.Context, id string) error {
	uuidID, err := parseUUID(id)
	if err != nil {
		return err
	}

	result, err := r.pool.Exec(ctx, `DELETE FROM users WHERE id = $1`, uuidID)

	if err != nil {
		return wrapError("delete user", err)
	}
	if result.RowsAffected() == 0 {
		return ErrNotFound
	}

	return nil
}

func scanUser(row pgx.Row) (model.User, error) {
	var user model.User

	err := row.Scan(
		&user.ID,
		&user.Username,
		&user.FullName,
		&user.PasswordHash,
		&user.Role,
		&user.CreatedAt,
		&user.UpdatedAt,
	)

	if err != nil {
		return model.User{}, fmt.Errorf("scan user: %w", err)
	}

	return user, nil
}
