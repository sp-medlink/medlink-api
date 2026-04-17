package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/users"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*users.User, error)
}

type GetUserInput struct {
	UserID string
}
