package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type UsersRolesRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateUserRoleInput) error
	GetOne(ctx context.Context, tx pgx.Tx, input GetUserRoleInput) (*UserRole, error)
}

type UserRole struct {
	UserID    string    `json:"user_id"`
	RoleID    int       `json:"role_id"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

type CreateUserRoleInput struct {
	UserID string
	RoleID int
}

type GetUserRoleInput struct {
	UserID string
	RoleID int
}

var (
	ErrUserRoleNotFound = herodot.ErrNotFound.WithReason("DATABASE: User_Role not found")
)
