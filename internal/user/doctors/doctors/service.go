package doctors

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/doctors/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/doctors/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

type Service interface {
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error)
}

type service struct {
	doctorDepartments domain.DoctorDepartmentsRepository
	organizations     domain.OrganizationsRepository
	departments       domain.DepartmentsRepository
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
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*organizations.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	if !org.IsActive {
		return nil, organizations.ErrOrgNotFound
	}

	return org, nil
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*departments.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, departments.ErrDepNotFound
	}
	if !dep.IsActive {
		return nil, departments.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorDepartmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	doc, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if doc.DepartmentID != input.DepartmentID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if doc.OrganizationID != input.OrganizationID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if !doc.IsActive {
		return nil, docdepts.ErrDocDepNotFound
	}
	if doc.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return nil, docdepts.ErrDocDepNotFound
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
	DoctorDepartment *docdepts.DoctorDepartment `json:"doctor_department"`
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
	DoctorDepartments []*docdepts.DoctorDepartment `json:"doctor_departments"`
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

	doctorDepartments, err := s.doctorDepartments.GetMany(ctx, domain.GetManyDoctorDepartmentsInput{
		DepartmentID: input.DepartmentID,
		IsActive:     true,
		DoctorID:     authdoc.GetCurrentDoctorID(ctx),
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorDepartmentsResponse{DoctorDepartments: doctorDepartments}, nil
}
