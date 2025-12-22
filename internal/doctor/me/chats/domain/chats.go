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
	ID                   string    `json:"id"`
	PatientUserID        string    `json:"patient_user_id"`
	PatientAvatarPath    string    `json:"patient_avatar_path"`
	PatientFirstName     string    `json:"patient_first_name"`
	PatientLastName      string    `json:"patient_last_name"`
	DoctorDepartmentID   string    `json:"doctor_department_id"`
	LastMessageCreatedAt time.Time `json:"last_message_created_at"`
	CreatedAt            time.Time `json:"created_at"`
	UpdatedAt            time.Time `json:"updated_at"`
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
	ErrChatExists         = herodot.ErrConflict.WithReason("DATABASE: Chat exists")
	ErrChatNotFound       = herodot.ErrNotFound.WithReason("DATABASE: Chat not found")
	ErrInvalidChatAttempt = herodot.ErrBadRequest.WithReason("DOCTOR: Attempt to create chat with themselves")
)
