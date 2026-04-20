package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

// Appointment status lifecycle. Migration 000004 enforces the enum
// values at the DB level via a CHECK constraint.
const (
	StatusScheduled  = "scheduled"
	StatusConfirmed  = "confirmed"
	StatusInProgress = "in_progress"
	StatusCompleted  = "completed"
	StatusCancelled  = "cancelled"
	StatusNoShow     = "no_show"
)

type AppointmentsRepository interface {
	Create(ctx context.Context, input CreateAppointmentInput) (string, error)
	GetOne(ctx context.Context, input GetAppointmentInput) (*Appointment, error)
	GetMany(ctx context.Context, input GetManyAppointmentsInput) ([]*Appointment, error)
	Update(ctx context.Context, input UpdateAppointmentInput) error
	Cancel(ctx context.Context, input CancelAppointmentInput) error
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
	Status             string    `json:"status"`
	CancellationReason string    `json:"cancellation_reason"`
	CancelledBy        *string   `json:"cancelled_by"`
	CreatedAt          time.Time `json:"created_at"`
	UpdatedAt          time.Time `json:"updated_at"`
	// Duration of the booked slot, pulled from the parent
	// `doctors_departments` row. The VC window is `[start-10m,
	// start+duration+10m]` so the client needs this to show an
	// accurate "Ready to join" signal.
	ApptDurationInMinutes int `json:"appt_duration_in_minutes"`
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

type CancelAppointmentInput struct {
	AppointmentID string
	Reason        string
	CancelledBy   string
}

type DeleteAppointmentInput struct {
	AppointmentID string
}

var (
	ErrApptExists             = herodot.ErrConflict.WithReason("DATABASE: Appointment exists")
	ErrApptNotFound           = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrInvalidApptAttempt     = herodot.ErrBadRequest.WithReason("USER: Attempt to book appointment with themselves")
	ErrApptNotOnline          = herodot.ErrBadRequest.WithReason("USER: Appointment is not online")
	ErrApptInactive           = herodot.ErrConflict.WithReason("USER: Appointment is inactive")
	ErrApptParentsInactive    = herodot.ErrConflict.WithReason("USER: Assigned doctor/department/organization is inactive")
	ErrApptAlreadyTerminal    = herodot.ErrConflict.WithReason("USER: Appointment is already completed, cancelled, or marked as no-show")
	ErrApptVCOutsideWindow    = herodot.ErrForbidden.WithReason("USER: Video call is only available near the appointment time")
	ErrApptNotBookable        = herodot.ErrBadRequest.WithReason("USER: Requested time is outside the doctor's schedule")
	ErrApptCancellationReason = herodot.ErrBadRequest.WithReason("USER: Cancellation reason is required")
)
