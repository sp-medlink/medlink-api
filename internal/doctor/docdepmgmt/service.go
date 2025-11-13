package docdepmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/docdepmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/docdepmgmt/domain"
)

type Service interface {
	CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error)
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorsDepartments(ctx context.Context) (*GetManyDoctorsDepartmentsResponse, error)
}

type service struct {
	doctorsDepartments domain.DoctorsDepartmentsRepository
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
		d.doctorsDepartments = adapters.NewDoctorsDepartmentsRepositoryPg(pg)
	}
}

type CreateDoctorDepartmentInput struct {
	DepartmentID string `json:"department_id"`
	Position     string `json:"position"`
	Description  string `json:"description"`
}

type CreateDoctorDepartmentResponse struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) CreateDoctorDepartment(ctx context.Context, input CreateDoctorDepartmentInput) (*CreateDoctorDepartmentResponse, error) {
	docDepId, err := s.doctorsDepartments.Create(ctx, nil, domain.CreateDoctorDepartmentInput{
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

type GetDoctorDepartmentResponse struct {
	DoctorDepartment *domain.DoctorDepartment `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	docDep, err := s.doctorsDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

type GetManyDoctorsDepartmentsResponse struct {
	DoctorsDepartments []*domain.DoctorDepartment `json:"doctors_departments"`
}

func (s *service) GetManyDoctorsDepartments(ctx context.Context) (*GetManyDoctorsDepartmentsResponse, error) {
	docsDeps, err := s.doctorsDepartments.GetMany(ctx, domain.GetManyDoctorsDepartmentsInput{
		DoctorID: authdoc.GetCurrentDoctorID(ctx),
		IsActive: true,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsDepartmentsResponse{DoctorsDepartments: docsDeps}, nil
}
