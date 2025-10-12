package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	Create(ctx context.Context, input CreateAppointmentInput) (string, error)
	Update(ctx context.Context, input UpdateAppointmentInput) error
}

type Appointment struct {
	ID             string    `json:"id"`
	UserID         string    `json:"user_id"`
	OrganizationID string    `json:"organization_id"`
	DoctorID       string    `json:"doctor_id"`
	Date           time.Time `json:"date"`
	Time           string    `json:"time"`
	CreatedAt      time.Time `json:"created_at"`
	UpdatedAt      time.Time `json:"updated_at"`
}

type CreateAppointmentInput struct {
	UserID         string
	OrganizationID string
	DoctorID       string
	Date           string
	Time           string
}

type UpdateAppointmentInput struct {
	ID   string
	Date string
	Time string
}

type GetAppointmentInput struct {
	ID             string
	UserID         string
	OrganizationID string
	DoctorID       string
	Date           string
	Time           string
}

var (
	ErrAppointmentNotFound = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
)
