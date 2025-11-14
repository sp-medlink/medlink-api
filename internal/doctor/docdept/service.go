package docdept

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/docdept/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/docdept/domain"
)

type Service interface {
	CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error)
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorsDepartments(ctx context.Context) (*GetManyDoctorsDepartmentsResponse, error)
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

// swagger-ui:parameters createDoctorDepartment
type createDoctorDepartmentParams struct {
	// in: body
	// required: true
	Body CreateDoctorDepartmentInput
}

// swagger-ui:model
type CreateDoctorDepartmentInput struct {
	DepartmentID string `json:"department_id"`
	Position     string `json:"position"`
	Description  string `json:"description"`
}

// swagger-ui:response createDoctorDepartmentResponse
type createDoctorDepartmentResponseWrapper struct {
	// in: body
	Body CreateDoctorDepartmentResponse
}

// swagger-ui:model
type CreateDoctorDepartmentResponse struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error) {
	docDepId, err := s.departments.Create(ctx, nil, domain.CreateDoctorDepartmentInput{
		DoctorID:     authdoc.GetCurrentDoctorID(ctx),
		DepartmentID: input.DepartmentID,
		Position:     input.Position,
		Description:  input.Description,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrDocDepExists
			}
		}

		return nil, err
	}

	return &CreateDoctorDepartmentResponse{DoctorDepartmentID: docDepId}, nil
}

type GetDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger-ui:response getDoctorDepartmentResponse
type getDoctorDepartmentResponseWrapper struct {
	// in: body
	Body GetDoctorDepartmentResponse
}

// swagger-ui:model
type GetDoctorDepartmentResponse struct {
	DoctorDepartment *domain.Department `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	docDep, err := s.departments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

// swagger-ui:response getManyDoctorsDepartmentsResponse
type getManyDoctorsDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDoctorsDepartmentsResponse
}

// swagger-ui:model
type GetManyDoctorsDepartmentsResponse struct {
	DoctorsDepartments []*domain.Department `json:"doctors_departments"`
}

func (s *service) GetManyDoctorsDepartments(ctx context.Context) (*GetManyDoctorsDepartmentsResponse, error) {
	docsDeps, err := s.departments.GetMany(ctx, domain.GetManyDoctorsDepartmentsInput{
		DoctorID: authdoc.GetCurrentDoctorID(ctx),
		IsActive: true,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsDepartmentsResponse{DoctorsDepartments: docsDeps}, nil
}
