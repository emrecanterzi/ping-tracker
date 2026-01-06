package user

import (
	"context"

	"github.com/google/uuid"
)

type userService struct {
	repo UserRepository
}

func NewUserService(repo UserRepository) *userService {
	return &userService{repo: repo}
}

func (s *userService) GetUserById(ctx context.Context, id string) (*User, error) {
	parsedUId, err := uuid.Parse(id)
	if err != nil {
		return nil, err
	}

	return s.repo.GetUserById(ctx, parsedUId)
}
