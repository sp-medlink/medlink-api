package domain

import (
	"context"

	"github.com/ory/herodot"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*User, error)
}

type User struct {
	Password string `json:"password"`
}

type GetUserInput struct {
	EmailOrPhoneOrIIN string
	Password          string
}

var (
	ErrUserNotFound = herodot.ErrNotFound.WithReason("DATABASE: User not found")
)
