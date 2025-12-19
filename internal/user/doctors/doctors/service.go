package doctors

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	adapters2 "github.com/sp-medlink/medlink-api/internal/user/doctors/doctors/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/user/doctors/doctors/domain"
)

type Service interface {
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error)
}

type service struct {
	doctorDepartments domain2.DoctorDepartmentsRepository
	organizations     domain2.OrganizationsRepository
	departments       domain2.DepartmentsRepository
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
		d.doctorDepartments = adapters2.NewDoctorDepartmentsRepositoryPg(pg)
		d.organizations = adapters2.NewOrganizationsRepositoryPg(pg)
		d.departments = adapters2.NewDepartmentsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*domain2.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain2.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	if !org.IsActive {
		return nil, domain2.ErrOrgNotFound
	}

	return org, nil
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*domain2.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain2.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, domain2.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorDepartmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*domain2.DoctorDepartment, error) {
	doc, err := s.doctorDepartments.GetOne(ctx, domain2.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if doc.DepartmentID != input.DepartmentID {
		return nil, domain2.ErrDocDepNotFound
	}
	if doc.OrganizationID != input.OrganizationID {
		return nil, domain2.ErrDocDepNotFound
	}

	return doc, nil
}

type GetDoctorDepartmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDoctorDepartmentResponseForUser
type getDoctorDepartmentResponseWrapper struct {
	// in: body
	Body GetDoctorDepartmentResponse
}

// swagger:model GetDoctorDepartmentResponseForUser
type GetDoctorDepartmentResponse struct {
	DoctorDepartment *domain2.DoctorDepartment `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

type GetManyDoctorDepartmentsInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
}

// swagger:response getManyDoctorDepartmentsResponseForUser
type getManyDoctorDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDoctorDepartmentsResponse
}

// swagger:model GetManyDoctorDepartmentsResponseForUser
type GetManyDoctorDepartmentsResponse struct {
	DoctorDepartments []*domain2.DoctorDepartment `json:"doctor_departments"`
}

func (s *service) GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	doctorDepartments, err := s.doctorDepartments.GetMany(ctx, domain2.GetManyDoctorDepartmentsInput{
		DepartmentID: input.DepartmentID,
		IsActive:     true,
		DoctorID:     authdoc.GetCurrentDoctorID(ctx),
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorDepartmentsResponse{DoctorDepartments: doctorDepartments}, nil
}
