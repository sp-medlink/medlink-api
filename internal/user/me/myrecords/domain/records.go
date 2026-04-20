package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

// Read-only patient-facing views over `encounters` and
// `prescriptions`. Each row is scoped to an appointment the caller
// owns — the service enforces that check.
type EncountersRepository interface {
	GetByAppointment(ctx context.Context, apptID string) (*Encounter, error)
}

type PrescriptionsRepository interface {
	GetManyByAppointment(ctx context.Context, apptID string) ([]*Prescription, error)
	GetManyByUser(ctx context.Context, input GetManyByUserInput) ([]*Prescription, error)
}

type AppointmentsRepository interface {
	OwnedByUser(ctx context.Context, userID, apptID string) (bool, error)
}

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

type Prescription struct {
	ID            string    `json:"id"`
	AppointmentID string    `json:"appointment_id"`
	DoctorID      string    `json:"doctor_id"`
	DrugName      string    `json:"drug_name"`
	Dose          string    `json:"dose"`
	Frequency     string    `json:"frequency"`
	DurationDays  *int      `json:"duration_days"`
	Notes         string    `json:"notes"`
	CreatedAt     time.Time `json:"created_at"`
}

type GetManyByUserInput struct {
	UserID string
	Limit  int
}

var (
	ErrEncounterNotFound    = herodot.ErrNotFound.WithReason("DATABASE: Encounter not found")
	ErrPrescriptionNotFound = herodot.ErrNotFound.WithReason("DATABASE: Prescription not found")
	ErrApptNotOwned         = herodot.ErrNotFound.WithReason("USER: Appointment not found")
)
