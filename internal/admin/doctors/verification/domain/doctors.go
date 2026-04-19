package domain

import (
	"context"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/doctors"
)

type DoctorsRepository interface {
	GetOne(ctx context.Context, input GetDoctorInput) (*doctors.Doctor, error)
	GetMany(ctx context.Context, input GetManyDoctorsInput) ([]*doctors.Doctor, error)
	UpdateStatus(ctx context.Context, input UpdateStatusInput) error
}

type GetDoctorInput struct {
	DoctorID string
}

type GetManyDoctorsInput struct {
	VerificationStatus string
	OrderBy            string
}

type UpdateStatusInput struct {
	DoctorID           string
	VerificationStatus string
	VerifiedBy         string
	RejectionReason    string
}

var (
	ErrInvalidStatus        = herodot.ErrBadRequest.WithReason("ADMIN: Invalid verification status")
	ErrRejectionReasonEmpty = herodot.ErrBadRequest.WithReason("ADMIN: Rejection/revocation reason is required")
	ErrDocAlreadyApproved   = herodot.ErrConflict.WithReason("ADMIN: Doctor is already approved")
	ErrDocNotPending        = herodot.ErrConflict.WithReason("ADMIN: Doctor is not pending verification")
	ErrDocNotApproved       = herodot.ErrConflict.WithReason("ADMIN: Only approved doctors can be revoked")
)
