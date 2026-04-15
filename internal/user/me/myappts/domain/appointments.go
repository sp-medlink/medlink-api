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
	DoctorAvatarPath   string    `json:"doctor_avatar_path"`
	DoctorFirstName    string    `json:"doctor_first_name"`
	DoctorLastName     string    `json:"doctor_last_name"`
	DepartmentID       string    `json:"department_id"`
	DepartmentName     string    `json:"department_name"`
	OrganizationID     string    `json:"organization_id"`
	OrganizationName   string    `json:"organization_name"`
	Date               time.Time `json:"date"`
	Time               time.Time `json:"time"`
	IsOnline           bool      `json:"is_online"`
	IsEnabled          bool      `json:"is_enabled"`
	IsOnSchedule       bool      `json:"is_on_schedule"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
}

type CreateAppointmentInput struct {
	UserID             string
	DoctorDepartmentID string
	Date               string
	Time               string
	IsOnline           bool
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
	IsOnline      bool
}

type DeleteAppointmentInput struct {
	AppointmentID string
}

var (
	ErrApptExists          = herodot.ErrConflict.WithReason("DATABASE: Appointment exists")
	ErrApptNotFound        = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrInvalidApptAttempt  = herodot.ErrBadRequest.WithReason("USER: Attempt to book appointment with themselves")
	ErrApptNotOnline       = herodot.ErrBadRequest.WithReason("USER: Appointment is not online")
	ErrApptInactive        = herodot.ErrConflict.WithReason("USER: Appointment is inactive")
	ErrApptParentsInactive = herodot.ErrConflict.WithReason("USER: Assigned doctor/department/organization is inactive")
)
