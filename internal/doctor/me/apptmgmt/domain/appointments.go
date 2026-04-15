package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type AppointmentsRepository interface {
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	SetOnScheduleStatus(ctx context.Context, input SetAppointmentStatusInput) error
}

// swagger:model AppointmentInfoForDoctor
type Appointment struct {
	ID                 string    `json:"id"`
	PatientUserID      string    `json:"patient_user_id"`
	PatientAvatarPath  string    `json:"patient_avatar_path"`
	PatientFirstName   string    `json:"patient_first_name"`
	PatientLastName    string    `json:"patient_last_name"`
	DoctorDepartmentID string    `json:"doctor_department_id"`
	Date               time.Time `json:"date"`
	Time               time.Time `json:"time"`
	IsEnabled          bool      `json:"is_enabled"`
	IsOnSchedule       bool      `json:"is_on_schedule"`
	IsOnline           bool      `json:"is_online"`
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

type SetAppointmentStatusInput struct {
	AppointmentID string
	IsOnSchedule  bool
}

var (
	ErrApptNotFound    = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrParentsInactive = herodot.ErrConflict.WithReason("DOCTOR: Appointment status will conflict with doctor/department/organization status")
	ErrApptNotOnline   = herodot.ErrBadRequest.WithReason("USER: Appointment is not online")
)
