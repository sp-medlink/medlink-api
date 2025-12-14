package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type ChatMessagesRepository interface {
	Create(ctx context.Context, input CreateChatMessageInput) error
	GetOne(ctx context.Context, input GetChatMessageInput) (*ChatMessage, error)
	GetMany(ctx context.Context, input GetManyChatMessagesInput) ([]*ChatMessage, error)
	Update(ctx context.Context, input UpdateChatMessageInput) error
	Delete(ctx context.Context, input DeleteChatMessageInput) error
}

type CreateChatMessageInput struct {
	ChatID  string
	UserID  string
	Content string
}

type GetChatMessageInput struct {
	MessageID string
}

type GetManyChatMessagesInput struct {
	ChatID string
}

type UpdateChatMessageInput struct {
	MessageID string
	UserID    string
	Content   string
}

type DeleteChatMessageInput struct {
	MessageID string
	UserID    string
}

// swagger:model UserChatMessage
type ChatMessage struct {
	ID        string    `json:"id"`
	ChatID    string    `json:"chat_id"`
	UserID    string    `json:"user_id"`
	Content   string    `json:"content"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`
}

var (
	ErrChatMessageNotFound = herodot.ErrNotFound.WithReason("DATABASE: ChatMessage not found")
)
