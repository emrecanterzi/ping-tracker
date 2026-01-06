package auth

import "github.com/emrecanterzi/ping-tracker/internal/user"

type LoginResponse struct {
	AccessToken string            `json:"access_token"`
	User        user.UserResponse `json:"user"`
}

type RegisterResponse struct {
	AccessToken string            `json:"access_token"`
	User        user.UserResponse `json:"user"`
}
