package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	Delete(ctx context.Context, input DeleteAppointmentInput) error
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

type GetManyAppointmentsInput struct {
	UserID string
}

type GetAppointmentInput struct {
	ID string
}

type DeleteAppointmentInput struct {
	ID string
}

var (
	ErrAppointmentNotFound = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
)
