package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
)

type DoctorsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDoctorInput) error
	GetOne(ctx context.Context, input GetDoctorInput) (*doctors.Doctor, error)
	Update(ctx context.Context, input UpdateDoctorInput) error
	Resubmit(ctx context.Context, input ResubmitDoctorInput) error
	Delete(ctx context.Context, tx pgx.Tx, input DeleteDoctorInput) error
}

type CreateDoctorInput struct {
	UserID           string
	Education        string
	Experience       string
	LicenseNumber    string
	LicenseCountry   string
	LicenseIssuedAt  string
	LicenseExpiresAt string
}

type GetDoctorInput struct {
	UserID string
}

type UpdateDoctorInput struct {
	UserID     string
	Education  string
	Experience string
}

// ResubmitDoctorInput replaces every submittable field on an existing
// doctor row and resets the verification state back to pending. Used
// when a doctor whose previous submission was rejected or revoked
// sends new credentials — the row is overwritten in place instead of
// destroying and recreating it, so the `doctor` role is preserved.
type ResubmitDoctorInput struct {
	UserID           string
	Education        string
	Experience       string
	LicenseNumber    string
	LicenseCountry   string
	LicenseIssuedAt  string
	LicenseExpiresAt string
}

type DeleteDoctorInput struct {
	UserID string
}

var (
	ErrDocExists             = herodot.ErrConflict.WithReason("DATABASE: Doctor exists")
	ErrLicenseNumberMissing  = herodot.ErrBadRequest.WithReason("DOCTOR: License number is required")
	ErrLicenseCountryMissing = herodot.ErrBadRequest.WithReason("DOCTOR: License country is required")
)
