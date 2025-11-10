package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
)

type UsersAvatarsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateUserAvatarInput) error
}

type CreateUserAvatarInput struct {
	UserID     string
	AvatarPath string
}
