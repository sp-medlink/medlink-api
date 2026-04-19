package authdoc

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	AuthenticateDoctorRequest(ctx context.Context) (*AuthenticateResponse, error)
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

type AuthenticateResponse struct {
	DoctorID           string `json:"doctor_id"`
	VerificationStatus string `json:"verification_status"`
}

func (s *service) AuthenticateDoctorRequest(ctx context.Context) (*AuthenticateResponse, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &AuthenticateResponse{
		DoctorID:           doc.ID,
		VerificationStatus: doc.VerificationStatus,
	}, nil
}

type contextKey string

var (
	ContextKeyDoctorID = contextKey("doctor_id")
)

func GetCurrentDoctorID(ctx context.Context) string {
	docId, ok := ctx.Value(ContextKeyDoctorID).(string)
	if !ok {
		return ""
	}

	return docId
}
