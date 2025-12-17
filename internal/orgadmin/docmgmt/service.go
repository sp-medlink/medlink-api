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
	doctors       domain.DoctorsRepository
	organizations domain.OrganizationsRepository
	departments   domain.DepartmentsRepository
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
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*domain.Organization, error) {
	return s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*domain.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, domain.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctor(ctx context.Context, input getDoctorInput) (*domain.Doctor, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if doc.DepartmentID != input.DepartmentID {
		return nil, domain.ErrDepNotFound
	}
	if doc.OrganizationID != input.OrganizationID {
		return nil, domain.ErrDepNotFound
	}

	return doc, nil
}

type GetDoctorInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDoctorResponse
type getDoctorResponseWrapper struct {
	// in: body
	Body GetDoctorResponse
}

// swagger:model GetDoctorResponseForOrgAdmin
type GetDoctorResponse struct {
	Doctor *domain.Doctor `json:"doctor"`
}

func (s *service) GetDoctor(ctx context.Context, input GetDoctorInput) (*GetDoctorResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	doctor, err := s.getDoctor(ctx, getDoctorInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorResponse{Doctor: doctor}, nil
}

type GetManyDoctorsInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
}

// swagger:response getManyDoctorsResponse
type getManyDoctorsResponseWrapper struct {
	// in: body
	Body GetManyDoctorsResponse
}

// swagger:model GetManyDoctorsResponseForOrgAdmin
type GetManyDoctorsResponse struct {
	Doctors []*domain.Doctor `json:"doctors"`
}

func (s *service) GetManyDoctors(ctx context.Context, input GetManyDoctorsInput) (*GetManyDoctorsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	doctors, err := s.doctors.GetMany(ctx, domain.GetManyDoctorsInput{
		DepartmentID: input.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsResponse{Doctors: doctors}, nil
}

type RemoveDoctorInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) RemoveDoctor(ctx context.Context, input RemoveDoctorInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	_, err = s.getDoctor(ctx, getDoctorInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return err
	}

	return s.doctors.Delete(ctx, domain.DeleteDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
}
