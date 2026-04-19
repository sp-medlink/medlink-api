package myverification

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/myverification/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/myverification/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	GetVerification(ctx context.Context) (*GetVerificationResponse, error)
}

type service struct {
	doctors domain.DoctorsRepository
}

var _ Service = (*service)(nil)

func NewService(opts ...option) *service {
	svc := &service{}
	for _, opt := range opts {
		opt(svc)
	}

	return svc
}

type option func(*service)

func WithPostgres(pg *pgxpool.Pool) option {
	return func(d *service) {
		d.doctors = adapters.NewDoctorsRepositoryPg(pg)
	}
}

// swagger:response getVerificationResponseForDoctor
type getVerificationResponseWrapper struct {
	// in: body
	Body GetVerificationResponse
}

// swagger:model GetVerificationResponseForDoctor
type GetVerificationResponse struct {
	VerificationStatus string     `json:"verification_status"`
	LicenseNumber      string     `json:"license_number"`
	LicenseCountry     string     `json:"license_country"`
	LicenseIssuedAt    *time.Time `json:"license_issued_at"`
	LicenseExpiresAt   *time.Time `json:"license_expires_at"`
	VerifiedBy         *string    `json:"verified_by"`
	VerifiedAt         *time.Time `json:"verified_at"`
	RejectionReason    string     `json:"rejection_reason"`
	SubmittedAt        time.Time  `json:"submitted_at"`
}

func (s *service) GetVerification(ctx context.Context) (*GetVerificationResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetVerificationResponse{
		VerificationStatus: doc.VerificationStatus,
		LicenseNumber:      doc.LicenseNumber,
		LicenseCountry:     doc.LicenseCountry,
		LicenseIssuedAt:    doc.LicenseIssuedAt,
		LicenseExpiresAt:   doc.LicenseExpiresAt,
		VerifiedBy:         doc.VerifiedBy,
		VerifiedAt:         doc.VerifiedAt,
		RejectionReason:    doc.RejectionReason,
		SubmittedAt:        doc.CreatedAt,
	}, nil
}
