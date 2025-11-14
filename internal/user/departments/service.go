package departments

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/departments/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/departments/domain"
)

type Service interface {
	GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error)
	GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error)
}

type service struct {
	departments domain.DepartmentsRepository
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
	}
}

type GetDepartmentInput struct {
	DepartmentID string `json:"department_id"`
}

// swagger-ui:response getDepartmentResponse
type getDepartmentResponseWrapper struct {
	// in: body
	Body GetDepartmentResponse
}

// swagger-ui:model GetPublicDepartmentResponse
type GetDepartmentResponse struct {
	Department *domain.Department `json:"department"`
}

func (s *service) GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetDepartmentResponse{Department: dep}, nil
}

type GetManyDepartmentsInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger-ui:response getManyDepartmentsResponse
type getManyDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDepartmentsResponse
}

// swagger-ui:model GetManyPublicDepartmentsResponse
type GetManyDepartmentsResponse struct {
	Departments []*domain.Department `json:"departments"`
}

func (s *service) GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error) {
	deps, err := s.departments.GetMany(ctx, domain.GetManyDepartmentsInput{
		OrganizationID: input.OrganizationID,
		IsActive:       true,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDepartmentsResponse{Departments: deps}, nil
}
