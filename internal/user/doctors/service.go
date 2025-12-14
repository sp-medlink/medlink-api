package doctors

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/domain"
)

type Service interface {
	GetDoctor(ctx context.Context, input GetDoctorInput) (*GetDoctorResponse, error)
	GetManyDoctors(ctx context.Context, input GetManyDoctorsInput) (*GetManyDoctorsResponse, error)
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

type GetDoctorInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDoctorResponse
type getDoctorResponseWrapper struct {
	// in: body
	Body GetDoctorResponse
}

// swagger:model GetPublicDoctorResponse
type GetDoctorResponse struct {
	Doctor *domain.Doctor `json:"doctor"`
}

func (s *service) GetDoctor(ctx context.Context, input GetDoctorInput) (*GetDoctorResponse, error) {
	doctor, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetDoctorResponse{Doctor: doctor}, nil
}

type GetManyDoctorsInput struct {
	DepartmentID string `json:"department_id"`
}

// swagger:response getManyDoctorsResponse
type getManyDoctorsResponseWrapper struct {
	// in: body
	Body GetManyDoctorsResponse
}

// swagger:model GetManyPublicDoctorsResponse
type GetManyDoctorsResponse struct {
	Doctors []*domain.Doctor `json:"doctors"`
}

func (s *service) GetManyDoctors(ctx context.Context, input GetManyDoctorsInput) (*GetManyDoctorsResponse, error) {
	doctors, err := s.doctors.GetMany(ctx, domain.GetManyDoctorsInput{
		DepartmentID: input.DepartmentID,
		IsActive:     true,
		DoctorID:     authdoc.GetCurrentDoctorID(ctx),
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsResponse{Doctors: doctors}, nil
}
