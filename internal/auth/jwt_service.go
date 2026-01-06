package auth

import (
	"context"
	"strings"
	"time"

	"github.com/emrecanterzi/ping-tracker/internal/errors"
	"github.com/emrecanterzi/ping-tracker/internal/user"
	"github.com/golang-jwt/jwt/v5"
	"github.com/google/uuid"
	"golang.org/x/crypto/bcrypt"
)

type JWTAuthService struct {
	userRepo  user.UserRepository
	secretKey string
}

func NewJWTAuthService(userRepo user.UserRepository, secretKey string) *JWTAuthService {
	return &JWTAuthService{
		userRepo:  userRepo,
		secretKey: secretKey,
	}
}

func (s *JWTAuthService) Login(ctx context.Context, email string, password string) (*user.User, string, error) {
	user, err := s.userRepo.GetUserByEmail(ctx, email)
	if err != nil {
		return nil, "", errors.NewNotFound("invalid credentials")
	}

	err = bcrypt.CompareHashAndPassword([]byte(user.Password), []byte(password))
	if err != nil {
		return nil, "", err
	}

	tokenString, err := generateToken(user, s.secretKey)
	if err != nil {
		return nil, "", err
	}

	return user, tokenString, nil
}

func (s *JWTAuthService) Register(ctx context.Context, email string, password string, username string) (*user.User, string, error) {
	passwordHash, err := bcrypt.GenerateFromPassword([]byte(password), bcrypt.DefaultCost)
	if err != nil {
		return nil, "", err
	}
	user := user.User{
		Email:    email,
		Password: string(passwordHash),
		Username: username,
	}

	createdUser, err := s.userRepo.CreateUser(ctx, &user)
	if err != nil {
		if strings.Contains(err.Error(), "duplicate key") {
			return nil, "", errors.NewBadRequest("username or email already exists")
		}
		return nil, "", errors.NewInternal(err)
	}
	tokenString, err := generateToken(createdUser, s.secretKey)
	if err != nil {
		return nil, "", err
	}

	return createdUser, tokenString, nil
}

func (s *JWTAuthService) ValidateToken(ctx context.Context, tokenString string) (*user.User, error) {
	token, err := jwt.Parse(tokenString, func(token *jwt.Token) (interface{}, error) {
		return []byte(s.secretKey), nil
	})

	if err != nil || !token.Valid {
		return nil, errors.NewUnauthorized("invalid token")
	}
	claims, ok := token.Claims.(jwt.MapClaims)
	if !ok {
		return nil, errors.NewUnauthorized("invalid claims")
	}

	userIdStr, ok := claims["user_id"].(string)
	if !ok {
		return nil, errors.NewUnauthorized("user_id not found in token")
	}

	id, err := uuid.Parse(userIdStr)
	if err != nil {
		return nil, errors.NewUnauthorized("invalid user_id")
	}

	return s.userRepo.GetUserById(ctx, id)
}

func generateToken(user *user.User, secretKey string) (string, error) {
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"user_id": user.Id.String(),
		"email":   user.Email,
		"exp":     time.Now().Add(time.Hour * 24).Unix(),
	})

	tokenString, err := token.SignedString([]byte(secretKey))
	if err != nil {
		return "", err
	}

	return tokenString, nil
}
