package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

// Appointments projection used purely for ownership checks — the
// endpoint only needs to verify the appointment belongs to this
// doctor's department (and to this doctor) before exposing the
// patient's health profile.
type AppointmentsRepository interface {
	GetBrief(ctx context.Context, apptID string) (*ApptBrief, error)
}

type ApptBrief struct {
	ID                 string `db:"id"`
	UserID             string `db:"user_id"`
	DoctorDepartmentID string `db:"doctor_dept_id"`
	DoctorID           string `db:"doctor_id"`
}

type ProfilesRepository interface {
	GetByUserID(ctx context.Context, userID string) (*Profile, error)
}

// swagger:model PatientHealthProfileForDoctor
type Profile struct {
	UserID                string    `json:"user_id"`
	BloodType             string    `json:"blood_type"`
	HeightCm              *int      `json:"height_cm"`
	WeightKg              *float64  `json:"weight_kg"`
	Allergies             string    `json:"allergies"`
	ChronicConditions     string    `json:"chronic_conditions"`
	CurrentMedications    string    `json:"current_medications"`
	EmergencyContactName  string    `json:"emergency_contact_name"`
	EmergencyContactPhone string    `json:"emergency_contact_phone"`
	Notes                 string    `json:"notes"`
	CreatedAt             time.Time `json:"created_at"`
	UpdatedAt             time.Time `json:"updated_at"`
}

var (
	ErrApptNotFound    = herodot.ErrNotFound.WithReason("DATABASE: Appointment not found")
	ErrApptWrongDoctor = herodot.ErrForbidden.WithReason("DOCTOR: Appointment does not belong to this doctor")
	ErrProfileNotFound = herodot.ErrNotFound.WithReason("DATABASE: Patient health profile not found")
)
