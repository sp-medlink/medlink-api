package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*User, error)
	Update(ctx context.Context, input UpdateUserInput) error
	Delete(ctx context.Context, input DeleteUserInput) error
}

// swagger:model MyProfileInfoForUser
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

type UpdateUserInput struct {
	UserID      string
	AvatarPath  string
	FirstName   string
	LastName    string
	IIN         string
	PhoneNumber string
	Email       string
	BirthDate   string
	Gender      string
	Address     string
}

type DeleteUserInput struct {
	UserID string
}

var (
	ErrUserNotFound = herodot.ErrNotFound.WithReason("DATABASE: User not found")
)
