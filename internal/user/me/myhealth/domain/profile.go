package domain

import (
	"context"
	"time"

	"github.com/ory/herodot"
)

type ProfilesRepository interface {
	// Upsert returns the row's latest state. Creates an empty row on
	// first read so the patient UI always has something to bind to.
	Upsert(ctx context.Context, input UpsertInput) (*Profile, error)
	GetByUserID(ctx context.Context, userID string) (*Profile, error)
}

// swagger:model PatientHealthProfile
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

type UpsertInput struct {
	UserID                string
	BloodType             string
	HeightCm              *int
	WeightKg              *float64
	Allergies             string
	ChronicConditions     string
	CurrentMedications    string
	EmergencyContactName  string
	EmergencyContactPhone string
	Notes                 string
}

var (
	ErrProfileNotFound = herodot.ErrNotFound.WithReason("DATABASE: Patient health profile not found")
)
