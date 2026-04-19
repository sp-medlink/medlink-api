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

type DeleteDoctorInput struct {
	UserID string
}

var (
	ErrDocExists             = herodot.ErrConflict.WithReason("DATABASE: Doctor exists")
	ErrLicenseNumberMissing  = herodot.ErrBadRequest.WithReason("DOCTOR: License number is required")
	ErrLicenseCountryMissing = herodot.ErrBadRequest.WithReason("DOCTOR: License country is required")
)
