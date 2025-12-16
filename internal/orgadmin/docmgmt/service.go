package docmgmt

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/docmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/docmgmt/domain"
)

type Service interface {
	GetDoctor(ctx context.Context, input GetDoctorInput) (*GetDoctorResponse, error)
	GetManyDoctors(ctx context.Context, input GetManyDoctorsInput) (*GetManyDoctorsResponse, error)
	RemoveDoctor(ctx context.Context, input RemoveDoctorInput) error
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

// swagger:response adminGetDoctorResponse
type getDoctorResponseWrapper struct {
	// in: body
	Body GetDoctorResponse
}

// swagger:model AdminGetPublicDoctorResponse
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

// swagger:response adminGetManyDoctorsResponse
type getManyDoctorsResponseWrapper struct {
	// in: body
	Body GetManyDoctorsResponse
}

// swagger:model AdminGetManyPublicDoctorsResponse
type GetManyDoctorsResponse struct {
	Doctors []*domain.Doctor `json:"doctors"`
}

func (s *service) GetManyDoctors(ctx context.Context, input GetManyDoctorsInput) (*GetManyDoctorsResponse, error) {
	doctors, err := s.doctors.GetMany(ctx, domain.GetManyDoctorsInput{
		DepartmentID: input.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsResponse{Doctors: doctors}, nil
}

type RemoveDoctorInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) RemoveDoctor(ctx context.Context, input RemoveDoctorInput) error {
	_, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	return s.doctors.Delete(ctx, domain.DeleteDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
}
