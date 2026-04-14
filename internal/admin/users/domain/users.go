package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*User, error)
	GetMany(ctx context.Context, input GetManyUsersInput) ([]*User, error)
	Delete(ctx context.Context, tx pgx.Tx, input DeleteUserInput) error
}

// swagger:model UserInfoForAdmin
type User struct {
	ID          string    `json:"id"`
	AvatarPath  string    `json:"avatar_path"`
	FirstName   string    `json:"first_name"`
	LastName    string    `json:"last_name"`
	IIN         string    `json:"iin"`
	PhoneNumber string    `json:"phone_number"`
	Email       string    `json:"email"`
	BirthDate   time.Time `json:"birth_date"`
	Gender      string    `json:"gender"`
	Address     string    `json:"address"`
	Roles       []string  `json:"roles"`
	CreatedAt   time.Time `json:"created_at"`
	UpdatedAt   time.Time `json:"updated_at"`
}

type GetUserInput struct {
	UserID string
}

type GetManyUsersInput struct {
	UserID string
}

type DeleteUserInput struct {
	UserID string
}

var (
	ErrUserNotFound      = herodot.ErrNotFound.WithReason("DATABASE: User not found")
	ErrInvalidDelAttempt = herodot.ErrForbidden.WithReason("ADMIN: Attempt to delete own patient profile")
)
