package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type UserRolesRepository interface {
	Create(ctx context.Context, input CreateUserRoleInput) error
	GetOne(ctx context.Context, input GetUserRoleInput) (*UserRole, error)
	GetMany(ctx context.Context, input GetManyUserRolesInput) ([]*UserRole, error)
	Delete(ctx context.Context, input DeleteUserRoleInput) error
}

// swagger:model UserRoleInfoForAdmin
type UserRole struct {
	UserID     string    `json:"user_id"`
	AvatarPath string    `json:"avatar_path"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	RoleID     int       `json:"role_id"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateUserRoleInput struct {
	UserID string
	RoleID int
}

type GetUserRoleInput struct {
	UserID string
	RoleID int
}

type GetManyUserRolesInput struct {
	RoleID int
}

type DeleteUserRoleInput struct {
	UserID string
	RoleID int
}

var (
	ErrUserRoleExists    = herodot.ErrConflict.WithReason("DATABASE: UserRole exists")
	ErrUserRoleNotFound  = herodot.ErrNotFound.WithReason("DATABASE: UserRole not found")
	ErrInvalidDelAttempt = herodot.ErrForbidden.WithReason("ADMIN: Attempt to remove own admin role")
)
