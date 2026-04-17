package departments

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/departments/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/departments/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

type Service interface {
	GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error)
	GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error)
}

type service struct {
	departments   domain.DepartmentsRepository
	organizations domain.OrganizationsRepository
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
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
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

type GetDepartmentInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
}

// swagger:response getDepartmentResponseForUser
type getDepartmentResponseWrapper struct {
	// in: body
	Body GetDepartmentResponse
}

// swagger:model GetDepartmentResponseForUser
type GetDepartmentResponse struct {
	Department *departments.Department `json:"department"`
}

func (s *service) GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	dep, err := s.getDepartment(ctx, getDepartmentInput{
		DepartmentID:   input.DepartmentID,
		OrganizationID: input.OrganizationID,
	})
	if err != nil {
		return nil, err
	}

	return &GetDepartmentResponse{Department: dep}, nil
}

type GetManyDepartmentsInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getManyDepartmentsResponseForUser
type getManyDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDepartmentsResponse
}

// swagger:model GetManyDepartmentsResponseForUser
type GetManyDepartmentsResponse struct {
	Departments []*departments.Department `json:"departments"`
}

func (s *service) GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	deps, err := s.departments.GetMany(ctx, domain.GetManyDepartmentsInput{
		OrganizationID: input.OrganizationID,
		IsActive:       true,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDepartmentsResponse{Departments: deps}, nil
}
