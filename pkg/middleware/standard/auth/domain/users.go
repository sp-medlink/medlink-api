package domain

import (
	"context"

	"github.com/ory/herodot"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*User, error)
}

type User struct {
}

type GetUserInput struct {
	ID string
}

var (
	ErrUserNotFound = herodot.ErrNotFound.WithReason("DATABASE: User not found")
)
