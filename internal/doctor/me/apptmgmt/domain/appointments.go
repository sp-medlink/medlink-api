package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	UpdateStatus(ctx context.Context, input SetAppointmentStatusInput) error
}

// swagger:model AppointmentInfoForDoctor
type Appointment struct {
	ID                       string    `json:"id"`
	PatientUserID            string    `json:"patient_user_id"`
	PatientAvatarPath        string    `json:"patient_avatar_path"`
	PatientFirstName         string    `json:"patient_first_name"`
	PatientLastName          string    `json:"patient_last_name"`
	DoctorDepartmentID       string    `json:"doctor_department_id"`
	Date                     time.Time `json:"date"`
	Time                     time.Time `json:"time"`
	IsOnSchedule             bool      `json:"is_on_schedule"`
	DoctorDepartmentIsActive bool      `json:"doctor_department_is_active"`
	DepartmentIsActive       bool      `json:"department_is_active"`
	OrganizationIsActive     bool      `json:"organization_is_active"`
	CreatedAt                time.Time `json:"created_at"`
	UpdatedAt                time.Time `json:"updated_at"`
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

type SetAppointmentStatusInput struct {
	AppointmentID string
	IsOnSchedule  bool
}

var (
	ErrApptNotFound = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
)
