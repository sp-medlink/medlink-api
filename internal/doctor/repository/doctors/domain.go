package doctors

import (
	"time"

	"github.com/ory/herodot"
)

const (
	VerificationStatusPending  = "pending"
	VerificationStatusApproved = "approved"
	VerificationStatusRejected = "rejected"
	VerificationStatusRevoked  = "revoked"
)

// swagger:model DoctorProfileInfoForDoctor
type Doctor struct {
	ID                 string     `json:"id"`
	UserID             string     `json:"user_id"`
	AvatarPath         string     `json:"avatar_path"`
	FirstName          string     `json:"first_name"`
	LastName           string     `json:"last_name"`
	Education          string     `json:"education"`
	Experience         string     `json:"experience"`
	CreatedAt          time.Time  `json:"created_at"`
	UpdatedAt          time.Time  `json:"updated_at"`
	LicenseNumber      string     `json:"license_number"`
	LicenseCountry     string     `json:"license_country"`
	LicenseIssuedAt    *time.Time `json:"license_issued_at"`
	LicenseExpiresAt   *time.Time `json:"license_expires_at"`
	VerificationStatus string     `json:"verification_status"`
	VerifiedBy         *string    `json:"verified_by"`
	VerifiedAt         *time.Time `json:"verified_at"`
	RejectionReason    string     `json:"rejection_reason"`
}

var (
	ErrDocNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor not found")
)
