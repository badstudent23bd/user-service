package users

import (
	"context"
	"database/sql"
	"fmt"

	"github.com/jmoiron/sqlx"

	"user-service/internal/repository"
	"user-service/pkg/modules"
)

type UserRepository struct {
	db *sqlx.DB
}

func NewUserRepository(db *sqlx.DB) *UserRepository {
	return &UserRepository{db: db}
}

func (r *UserRepository) GetUsers(ctx context.Context) ([]modules.User, error) {
	var users []modules.User
	query := `
		SELECT id, name, email, age, role
		FROM users
		ORDER BY id
	`

	if err := r.db.SelectContext(ctx, &users, query); err != nil {
		return nil, fmt.Errorf("select users: %w", err)
	}

	return users, nil
}

func (r *UserRepository) GetUserByID(ctx context.Context, id int64) (*modules.User, error) {
	var user modules.User
	query := `
		SELECT id, name, email, age, role
		FROM users
		WHERE id = $1
	`

	if err := r.db.GetContext(ctx, &user, query, id); err != nil {
		if err == sql.ErrNoRows {
			return nil, fmt.Errorf("id=%d: %w", id, repository.ErrUserNotFound)
		}
		return nil, fmt.Errorf("get user by id: %w", err)
	}

	return &user, nil
}

func (r *UserRepository) CreateUser(ctx context.Context, user modules.User) (int64, error) {
	var id int64
	query := `
		INSERT INTO users (name, email, age, role)
		VALUES ($1, $2, $3, $4)
		RETURNING id
	`

	if err := r.db.QueryRowxContext(ctx, query, user.Name, user.Email, user.Age, user.Role).Scan(&id); err != nil {
		return 0, fmt.Errorf("insert user: %w", err)
	}

	return id, nil
}

func (r *UserRepository) UpdateUser(ctx context.Context, user modules.User) error {
	query := `
		UPDATE users
		SET name = $1,
		    email = $2,
		    age = $3,
		    role = $4
		WHERE id = $5
	`

	result, err := r.db.ExecContext(ctx, query, user.Name, user.Email, user.Age, user.Role, user.ID)
	if err != nil {
		return fmt.Errorf("update user: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected after update: %w", err)
	}
	if rows == 0 {
		return fmt.Errorf("id=%d: %w", user.ID, repository.ErrUserNotFound)
	}

	return nil
}

func (r *UserRepository) DeleteUserByID(ctx context.Context, id int64) (int64, error) {
	query := `DELETE FROM users WHERE id = $1`

	result, err := r.db.ExecContext(ctx, query, id)
	if err != nil {
		return 0, fmt.Errorf("delete user: %w", err)
	}

	rows, err := result.RowsAffected()
	if err != nil {
		return 0, fmt.Errorf("rows affected after delete: %w", err)
	}
	if rows == 0 {
		return 0, fmt.Errorf("id=%d: %w", id, repository.ErrUserNotFound)
	}

	return rows, nil
}
