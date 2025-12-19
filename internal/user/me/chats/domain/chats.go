package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type ChatsRepository interface {
	Create(ctx context.Context, input CreateChatInput) (string, error)
	GetOne(ctx context.Context, input GetChatInput) (*Chat, error)
	GetMany(ctx context.Context, input GetManyChatsInput) ([]*Chat, error)
	Delete(ctx context.Context, input DeleteChatInput) error
}

// swagger:model ChatInfoForUser
type Chat struct {
	ID                   string    `json:"id"`
	UserID               string    `json:"user_id"`
	DoctorDepartmentID   string    `json:"doctor_department_id"`
	DoctorAvatarPath     string    `json:"doctor_avatar_path"`
	DoctorFirstName      string    `json:"doctor_first_name"`
	DoctorLastName       string    `json:"doctor_last_name"`
	LastMessageCreatedAt time.Time `json:"last_message_created_at"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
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
	ErrChatNotFound       = herodot.ErrNotFound.WithReason("DATABASE: Chat not found")
	ErrInvalidChatAttempt = herodot.ErrBadRequest.WithReason("USER: Attempt to create chat with themselves")
)
