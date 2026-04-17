package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/user/repository/chats"
)

type ChatsRepository interface {
	Create(ctx context.Context, input CreateChatInput) (string, error)
	GetOne(ctx context.Context, input GetChatInput) (*chats.Chat, error)
	GetMany(ctx context.Context, input GetManyChatsInput) ([]*chats.Chat, error)
	Delete(ctx context.Context, input DeleteChatInput) error
}

type CreateChatInput struct {
	UserID             string
	DoctorDepartmentID string
}

type GetChatInput struct {
	ChatID string
}

type GetManyChatsInput struct {
	UserID  string
	OrderBy string
}

type DeleteChatInput struct {
	ChatID string
}

var (
	ErrChatExists         = herodot.ErrConflict.WithReason("DATABASE: Chat exists")
	ErrInvalidChatAttempt = herodot.ErrBadRequest.WithReason("USER: Attempt to create chat with themselves")
)
