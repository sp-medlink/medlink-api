package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	Update(ctx context.Context, input UpdateAppointmentInput) error
}

// swagger:model AppointmentInfoForDoctor
type Appointment struct {
	ID                 string    `json:"id"`
	PatientID          string    `json:"patient_id"`
	PatientAvatarPath  string    `json:"patient_avatar_path"`
	PatientFirstName   string    `json:"patient_first_name"`
	PatientLastName    string    `json:"patient_last_name"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	Date               time.Time `json:"date"`
	Time               time.Time `json:"time"`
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

type UpdateAppointmentInput struct {
	AppointmentID string
	IsOnSchedule  bool
}

var (
	ErrApptNotFound = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
)
