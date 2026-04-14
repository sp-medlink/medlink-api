package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type VideoCallsRepository interface {
	GetOne(ctx context.Context, input GetVideoCallInput) (*VideoCall, error)
	SetAsActive(ctx context.Context, tx pgx.Tx, input SetVideoCallAsActiveInput) error
	SetAsEnded(ctx context.Context, tx pgx.Tx, input SetVideoCallAsEndedInput) error
}

type VideoCall struct {
	ID            string    `json:"id"`
	AppointmentID string    `json:"appointment_id"`
	PatientUserID string    `json:"patient_user_id"`
	DoctorUserID  string    `json:"doctor_user_id"`
	Status        string    `json:"status"`
	StartedAt     time.Time `json:"started_at"`
	EndedAt       time.Time `json:"ended_at"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type GetVideoCallInput struct {
	CallID string
}

type SetVideoCallAsActiveInput struct {
	CallID   string
	StatusID int
}

type SetVideoCallAsEndedInput struct {
	CallID   string
	StatusID int
}

var (
	ErrVideoCallNotFound = herodot.ErrNotFound.WithReason("DATABASE: VideoCall not found")
)
