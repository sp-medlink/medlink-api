package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/repository/chats"
)

type ChatsRepository interface {
	GetOne(ctx context.Context, input GetChatInput) (*chats.Chat, error)
}

type GetChatInput struct {
	ChatID string
}
