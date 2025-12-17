package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	Create(ctx context.Context, input CreateAppointmentInput) (string, error)
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	Update(ctx context.Context, input UpdateAppointmentInput) error
	Delete(ctx context.Context, input DeleteAppointmentInput) error
}

// swagger:model AppointmentInfoForUser
type Appointment struct {
	ID                 string    `json:"id"`
	UserID             string    `json:"user_id"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	DoctorID           string    `json:"doctor_id"`
	AvatarPath         string    `json:"avatar_path"`
	FirstName          string    `json:"first_name"`
	LastName           string    `json:"last_name"`
	DepartmentID       string    `json:"department_id"`
	DepartmentName     string    `json:"department_name"`
	OrganizationID     string    `json:"organization_id"`
	OrganizationName   string    `json:"organization_name"`
	Date               time.Time `json:"date"`
	Time               time.Time `json:"time"`
	IsOnSchedule       bool      `json:"is_on_schedule"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateAppointmentInput struct {
	UserID             string
	DoctorDepartmentID string
	Date               string
	Time               string
}

type GetAppointmentInput struct {
	AppointmentID string
}

type GetManyAppointmentsInput struct {
	UserID  string
	OrderBy string
}

type UpdateAppointmentInput struct {
	AppointmentID string
	Date          string
	Time          string
}

type DeleteAppointmentInput struct {
	AppointmentID string
}

var (
	ErrAppointmentExists   = herodot.ErrConflict.WithReason("DATABASE: Appointment exists")
	ErrAppointmentNotFound = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrInvalidAppointment  = herodot.ErrBadRequest.WithReason("Attempt to book appointment with themself")
)
