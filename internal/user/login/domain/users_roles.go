package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type UsersRolesRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateUserRoleInput) error
}

type CreateUserRoleInput struct {
	UserID string
	RoleID int
}
