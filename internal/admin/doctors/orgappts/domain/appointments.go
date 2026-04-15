package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	Delete(ctx context.Context, input DeleteAppointmentInput) error
}

// swagger:model AppointmentInfoForAdmin
type Appointment struct {
	ID                 string    `json:"id"`
	PatientUserID      string    `json:"patient_user_id"`
	PatientAvatarPath  string    `json:"patient_avatar_path"`
	PatientFirstName   string    `json:"patient_first_name"`
	PatientLastName    string    `json:"patient_last_name"`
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

type GetAppointmentInput struct {
	AppointmentID string
}

type GetManyAppointmentsInput struct {
	DoctorDepartmentID string
	OrderBy            string
	DateFrom           string
	DateTo             string
}

type DeleteAppointmentInput struct {
	AppointmentID string
}

var (
	ErrApptNotFound      = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrInvalidDelAttempt = herodot.ErrForbidden.WithReason("ADMIN: Attempt to delete own appointment")
)
