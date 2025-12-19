package mydepts

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydepts/domain"
)

type Service interface {
	CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error)
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorDepartments(ctx context.Context) (*GetManyDoctorDepartmentsResponse, error)
}

type service struct {
	doctorDepartments domain.DoctorDepartmentsRepository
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
	}
}

// swagger:parameters createDoctorDepartment
type createDoctorDepartmentParams struct {
	// in: body
	// required: true
	Body CreateDoctorDepartmentInput
}

// swagger:model
type CreateDoctorDepartmentInput struct {
	DepartmentID string `json:"department_id"`
	Position     string `json:"position"`
	Description  string `json:"description"`
}

// swagger:response createDoctorDepartmentResponse
type createDoctorDepartmentResponseWrapper struct {
	// in: body
	Body CreateDoctorDepartmentResponse
}

// swagger:model
type CreateDoctorDepartmentResponse struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error) {
	docDepId, err := s.doctorDepartments.Create(ctx, nil, domain.CreateDoctorDepartmentInput{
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

// swagger:response getDoctorDepartmentResponseForDoctor
type getDoctorDepartmentResponseWrapper struct {
	// in: body
	Body GetDoctorDepartmentResponse
}

// swagger:model GetDoctorDepartmentResponseForDoctor
type GetDoctorDepartmentResponse struct {
	DoctorDepartment *domain.DoctorDepartment `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrDocDepNotFound
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

// swagger:response getManyDoctorDepartmentsResponseForDoctor
type getManyDoctorDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDoctorDepartmentsResponse
}

// swagger:model GetManyDoctorDepartmentsResponseForDoctor
type GetManyDoctorDepartmentsResponse struct {
	DoctorsDepartments []*domain.DoctorDepartment `json:"doctors_departments"`
}

func (s *service) GetManyDoctorDepartments(ctx context.Context) (*GetManyDoctorDepartmentsResponse, error) {
	docsDeps, err := s.doctorDepartments.GetMany(ctx, domain.GetManyDoctorsDepartmentsInput{
		DoctorID: authdoc.GetCurrentDoctorID(ctx),
		IsActive: true,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorDepartmentsResponse{DoctorsDepartments: docsDeps}, nil
}
