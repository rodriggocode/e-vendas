package domain

import (
	"context"
)

type UserRepository interface {
	CreateUser(ctx context.Context, user User) (int, error)
	GetUsers(ctx context.Context) ([]User, error)
	UpdateUser(ctx context.Context, id int, name, email, phone string) (User, error)
	DeleteUser(ctx context.Context, id int) error
	UserByID(ctx context.Context, id int) (User, error)
	PasswordHashByID(ctx context.Context, id int) (string, error)
}
