package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

// Status enum kept in sync with myappts — both modules write to the
// same `appointments` table. Drift is caught by the DB CHECK at
// insert/update time.
const (
	StatusScheduled  = "scheduled"
	StatusConfirmed  = "confirmed"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
	StatusNoShow     = "no_show"
)

type AppointmentsRepository interface {
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	SetOnScheduleStatus(ctx context.Context, input SetAppointmentStatusInput) error
	SetStatus(ctx context.Context, input SetStatusInput) error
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
	IsOnline           bool      `json:"is_online"`
	IsEnabled          bool      `json:"is_enabled"`
	IsOnSchedule       bool      `json:"is_on_schedule"`
	Status             string    `json:"status"`
	CancellationReason string    `json:"cancellation_reason"`
	CancelledBy        *string   `json:"cancelled_by"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	// Slot duration pulled from the parent `doctors_departments` row so
	// the client can compute the VC availability window
	// `[start-10m, start+duration+10m]`.
	ApptDurationInMinutes int `json:"appt_duration_in_minutes"`
}

type GetAppointmentInput struct {
	AppointmentID string
}

type GetManyAppointmentsInput struct {
	DoctorDepartmentID string
	DateFrom           string
	DateTo             string
	OrderBy            string
}

type SetAppointmentStatusInput struct {
	AppointmentID string
	IsOnSchedule  bool
}

type SetStatusInput struct {
	AppointmentID      string
	Status             string
	CancellationReason string
	CancelledBy        string
}

var (
	ErrApptNotFound           = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrApptParentsInactive    = herodot.ErrConflict.WithReason("DOCTOR: Parent doctor/department/organization is inactive")
	ErrApptNotOnline          = herodot.ErrBadRequest.WithReason("DOCTOR: Appointment is not online")
	ErrApptInactive           = herodot.ErrConflict.WithReason("DOCTOR: Appointment is inactive")
	ErrApptInvalidTransition  = herodot.ErrConflict.WithReason("DOCTOR: Invalid appointment status transition")
	ErrApptInvalidStatus      = herodot.ErrBadRequest.WithReason("DOCTOR: Unknown appointment status")
	ErrApptCancellationReason = herodot.ErrBadRequest.WithReason("DOCTOR: Cancellation reason is required")
	ErrApptVCOutsideWindow    = herodot.ErrForbidden.WithReason("DOCTOR: Video call is only available near the appointment time")
)
