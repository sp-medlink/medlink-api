package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type EncountersRepository interface {
	Upsert(ctx context.Context, input UpsertInput) error
	GetByAppointment(ctx context.Context, apptID string) (*Encounter, error)
}

// Appointments here is a minimal projection — we only need the four
// fields required to enforce the "encounter belongs to this doctor's
// department and is in a post-start state" rule.
type AppointmentsRepository interface {
	GetBrief(ctx context.Context, apptID string) (*ApptBrief, error)
}

// swagger:model EncounterInfo
type Encounter struct {
	ID            string    `json:"id"`
	AppointmentID string    `json:"appointment_id"`
	DoctorID      string    `json:"doctor_id"`
	Note          string    `json:"note"`
	Diagnosis     string    `json:"diagnosis"`
	FollowUp      string    `json:"follow_up"`
	CreatedAt     time.Time `json:"created_at"`
	UpdatedAt     time.Time `json:"updated_at"`
}

type UpsertInput struct {
	AppointmentID string
	DoctorID      string
	Note          string
	Diagnosis     string
	FollowUp      string
}

type ApptBrief struct {
	ID                 string
	UserID             string // patient
	DoctorDepartmentID string
	DoctorID           string // resolved from doctor_departments
	Status             string
}

var (
	ErrEncounterNotFound = herodot.ErrNotFound.WithReason("DATABASE: Encounter not found")
	ErrApptNotFound      = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrApptWrongDoctor   = herodot.ErrForbidden.WithReason("DOCTOR: Appointment belongs to another doctor")
	ErrApptNotOngoing    = herodot.ErrConflict.WithReason("DOCTOR: Encounter requires appointment status in_progress or completed")
)
