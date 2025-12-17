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

// swagger:model ChatInfoForDoctor
type Chat struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	AvatarPath         string    `json:"avatar_path"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateChatInput struct {
	DoctorDepartmentID string
	UserID             string
}

type GetChatInput struct {
	ChatID string
}

type GetManyChatsInput struct {
	DoctorDepartmentID string
	OrderBy            string
}

type DeleteChatInput struct {
	ChatID string
}

var (
	ErrChatExists   = herodot.ErrConflict.WithReason("DATABASE: Message exists")
	ErrChatNotFound = herodot.ErrNotFound.WithReason("DATABASE: Message not found")
	ErrInvalidChat  = herodot.ErrBadRequest.WithReason("DOCTOR: Attempt to create chat with themself")
)
