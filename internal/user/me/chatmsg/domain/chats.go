package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/models"
)

type ChatsRepository interface {
	GetOne(ctx context.Context, input GetChatInput) (*models.Chat, error)
}

type GetChatInput struct {
	ChatID string
}
