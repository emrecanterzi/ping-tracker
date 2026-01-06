package user

import (
	"context"
)

type UserService interface {
	GetUserById(ctx context.Context, id string) (*User, error)
}
