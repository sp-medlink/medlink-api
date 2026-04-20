package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type PrescriptionsRepository interface {
	Create(ctx context.Context, input CreateInput) (string, error)
	GetManyByAppointment(ctx context.Context, apptID string) ([]*Prescription, error)
	Delete(ctx context.Context, id string) error
}

// Small appointment projection — the service needs (owner, dept, doctor,
// status) to enforce "only this doctor can prescribe for this appt".
type AppointmentsRepository interface {
	GetBrief(ctx context.Context, apptID string) (*ApptBrief, error)
}

// swagger:model PrescriptionInfo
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

type CreateInput struct {
	AppointmentID string
	DoctorID      string
	DrugName      string
	Dose          string
	Frequency     string
	DurationDays  *int
	Notes         string
}

type ApptBrief struct {
	ID                 string
	UserID             string
	DoctorDepartmentID string
	DoctorID           string
	Status             string
}

var (
	ErrPrescriptionNotFound = herodot.ErrNotFound.WithReason("DATABASE: Prescription not found")
	ErrApptNotFound         = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrApptWrongDoctor      = herodot.ErrForbidden.WithReason("DOCTOR: Appointment belongs to another doctor")
	ErrApptNotOngoing       = herodot.ErrConflict.WithReason("DOCTOR: Can only prescribe on in_progress or completed appointments")
	ErrDrugNameMissing      = herodot.ErrBadRequest.WithReason("DOCTOR: Drug name is required")
)
