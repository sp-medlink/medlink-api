package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type ChatMessagesRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateChatMessageInput) (string, error)
	GetOne(ctx context.Context, input GetChatMessageInput) (*ChatMessage, error)
	GetMany(ctx context.Context, input GetManyChatMessagesInput) ([]*ChatMessage, error)
	Update(ctx context.Context, input UpdateChatMessageInput) error
	Delete(ctx context.Context, input DeleteChatMessageInput) error
}

// swagger:model
type ChatMessage struct {
	ID           string    `json:"id"`
	ChatID       string    `json:"chat_id"`
	SenderUserID string    `json:"sender_user_id"`
	TextContent  string    `json:"text_content"`
	CreatedAt    time.Time `json:"created_at"`
	UpdatedAt    time.Time `json:"updated_at"`
}

type CreateChatMessageInput struct {
	ChatID      string
	SenderID    string
	TextContent string
}

type GetChatMessageInput struct {
	ChatMessageID string
}

type GetManyChatMessagesInput struct {
	ChatID  string
	OrderBy string
}

type UpdateChatMessageInput struct {
	ChatMessageID string
	TextContent   string
}

type DeleteChatMessageInput struct {
	ChatMessageID string
}

var (
	ErrChatMsgNotFound           = herodot.ErrNotFound.WithReason("DATABASE: ChatMessage not found")
	ErrEmptyMsgAttempt           = herodot.ErrBadRequest.WithReason("USER: Attempt to send empty message")
	ErrInvalidUpdOrDelMsgAttempt = herodot.ErrBadRequest.WithReason("USER: Attempt to update/delete message not created by sender")
)
