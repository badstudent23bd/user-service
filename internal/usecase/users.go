package usecase

import (
	"context"
	"fmt"

	"user-service/internal/repository"
	"user-service/pkg/modules"
)

type UserUsecase interface {
	GetUsers(ctx context.Context) ([]modules.User, error)
	GetUserByID(ctx context.Context, id int64) (*modules.User, error)
	CreateUser(ctx context.Context, user modules.User) (int64, error)
	UpdateUser(ctx context.Context, user modules.User) error
	DeleteUserByID(ctx context.Context, id int64) (int64, error)
}

type userUsecase struct {
	repo repository.UserRepository
}

func NewUserUsecase(repo repository.UserRepository) UserUsecase {
	return &userUsecase{repo: repo}
}

func (u *userUsecase) GetUsers(ctx context.Context) ([]modules.User, error) {
	users, err := u.repo.GetUsers(ctx)
	if err != nil {
		return nil, fmt.Errorf("usecase get users: %w", err)
	}
	return users, nil
}

func (u *userUsecase) GetUserByID(ctx context.Context, id int64) (*modules.User, error) {
	user, err := u.repo.GetUserByID(ctx, id)
	if err != nil {
		return nil, fmt.Errorf("usecase get user by id: %w", err)
	}
	return user, nil
}

func (u *userUsecase) CreateUser(ctx context.Context, user modules.User) (int64, error) {
	if user.Name == "" || user.Email == "" || user.Role == "" {
		return 0, fmt.Errorf("name, email and role are required")
	}
	if user.Age < 0 {
		return 0, fmt.Errorf("age must be non-negative")
	}

	id, err := u.repo.CreateUser(ctx, user)
	if err != nil {
		return 0, fmt.Errorf("usecase create user: %w", err)
	}
	return id, nil
}

func (u *userUsecase) UpdateUser(ctx context.Context, user modules.User) error {
	if user.ID <= 0 {
		return fmt.Errorf("id must be positive")
	}
	if user.Name == "" || user.Email == "" || user.Role == "" {
		return fmt.Errorf("name, email and role are required")
	}
	if user.Age < 0 {
		return fmt.Errorf("age must be non-negative")
	}

	if err := u.repo.UpdateUser(ctx, user); err != nil {
		return fmt.Errorf("usecase update user: %w", err)
	}
	return nil
}

func (u *userUsecase) DeleteUserByID(ctx context.Context, id int64) (int64, error) {
	if id <= 0 {
		return 0, fmt.Errorf("id must be positive")
	}

	rows, err := u.repo.DeleteUserByID(ctx, id)
	if err != nil {
		return 0, fmt.Errorf("usecase delete user: %w", err)
	}
	return rows, nil
}
