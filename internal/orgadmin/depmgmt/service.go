package depmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/depmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/depmgmt/domain"
)

type Service interface {
	CreateDepartment(ctx context.Context, input CreateDepartmentInput) (*CreateDepartmentResponse, error)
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

// swagger:parameters createDepartment
type createDepartmentParamsWrapper struct {
	// in: body
	// required: true
	Body CreateDepartmentParams
}

// swagger:model
type CreateDepartmentParams struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type CreateDepartmentInput struct {
	OrganizationID string `json:"organization_id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
}

// swagger:response createDepartmentResponse
type createOrganizationResponseWrapper struct {
	// in: body
	Body CreateDepartmentResponse
}

// swagger:model
type CreateDepartmentResponse struct {
	DepartmentID string `json:"department_id"`
}

func (s *service) CreateDepartment(ctx context.Context, input CreateDepartmentInput) (*CreateDepartmentResponse, error) {
	depId, err := s.departments.Create(ctx, nil, domain.CreateDepartmentInput{
		OrganizationID: input.OrganizationID,
		Name:           input.Name,
		Code:           input.Code,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrDepExists
			}
		}

		return nil, err
	}

	return &CreateDepartmentResponse{DepartmentID: depId}, nil
}

type GetDepartmentInput struct {
	DepartmentID string `json:"department_id"`
}

// swagger:response getDepartmentResponse
type getDepartmentResponseWrapper struct {
	// in: body
	Body GetDepartmentResponse
}

// swagger:model AdminViewDepartmentResponse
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

// swagger:response getManyDepartmentsResponse
type getManyDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDepartmentsResponse
}

// swagger:model AdminViewManyDepartmentsResponse
type GetManyDepartmentsResponse struct {
	Departments []*domain.Department `json:"departments"`
}

func (s *service) GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error) {
	deps, err := s.departments.GetMany(ctx, domain.GetManyDepartmentsInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return &GetManyDepartmentsResponse{Departments: deps}, nil
}
