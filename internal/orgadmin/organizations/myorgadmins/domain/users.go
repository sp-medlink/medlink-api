package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
)

type UsersRepository interface {
	GetOne(ctx context.Context, input GetUserInput) (*models.User, error)
}

type GetUserInput struct {
	UserID string
}
