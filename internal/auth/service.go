package auth

import (
	"context"

	"github.com/emrecanterzi/ping-tracker/internal/user"
)

type AuthService interface {
	Login(ctx context.Context, email string, password string) (*user.User, string, error)
	Register(ctx context.Context, email string, password string, username string) (*user.User, string, error)
	ValidateToken(ctx context.Context, token string) (*user.User, error)
}
