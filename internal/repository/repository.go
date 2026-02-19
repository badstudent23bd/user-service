package repository

import (
	"context"
	"errors"

	"user-service/pkg/modules"
)

var ErrUserNotFound = errors.New("user not found")

type UserRepository interface {
	GetUsers(ctx context.Context) ([]modules.User, error)
	GetUserByID(ctx context.Context, id int64) (*modules.User, error)
	CreateUser(ctx context.Context, user modules.User) (int64, error)
	UpdateUser(ctx context.Context, user modules.User) error
	DeleteUserByID(ctx context.Context, id int64) (int64, error)
}

type Repositories struct {
	User UserRepository
}
