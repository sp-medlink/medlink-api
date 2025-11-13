package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type UsersRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateUserInput) (string, error)
	GetOne(ctx context.Context, input GetUserInput) (*User, error)
}

type User struct {
	ID        string    `json:"id"`
	Password  string    `json:"password"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserInput struct {
	AvatarPath     string
	FirstName      string
	LastName       string
	IIN            string
	PhoneNumber    string
	Email          string
	HashedPassword string
	BirthDate      string
	Gender         string
	Address        string
}

type GetUserInput struct {
	EmailOrPhoneOrIIN string
}

var (
	ErrUserExists      = herodot.ErrConflict.WithReason("DATABASE: User exists")
	ErrUserNotFound    = herodot.ErrNotFound.WithReason("DATABASE: User not found")
	ErrInvalidPassword = herodot.ErrUnauthorized.WithReason("DATABASE: Invalid password")
)
