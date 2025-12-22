package myorgdepts

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/departments/myorgdepts/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateDepartment(ctx context.Context, input CreateDepartmentInput) (*CreateDepartmentResponse, error)
	GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error)
	GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error)
	UpdateDepartment(ctx context.Context, input UpdateDepartmentInput) error
	DeleteDepartment(ctx context.Context, input DeleteDepartmentInput) error
	SetDepartmentStatus(ctx context.Context, input SetDepartmentStatusInput) error
}

type service struct {
	pg                *pgxpool.Pool
	departments       domain.DepartmentsRepository
	organizations     domain.OrganizationsRepository
	orgAdmins         domain.OrgsAdminsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
	doctorSchedule    domain.ScheduleRepository
	appointments      domain.AppointmentsRepository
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
		d.pg = pg
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.orgAdmins = adapters.NewOrgsAdminsRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.doctorSchedule = adapters.NewScheduleRepositoryPg(pg)
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*domain.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.orgAdmins.GetOne(ctx, domain.GetOrgAdminInput{
		OrganizationID: input.OrganizationID,
		AdminID:        auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		if errors.Is(err, domain.ErrOrgAdminNotFound) {
			return nil, domain.ErrOrgNotFound
		}
		return nil, err
	}

	return org, nil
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
type createDepartmentResponseWrapper struct {
	// in: body
	Body CreateDepartmentResponse
}

// swagger:model
type CreateDepartmentResponse struct {
	DepartmentID string `json:"department_id"`
}

func (s *service) CreateDepartment(ctx context.Context, input CreateDepartmentInput) (*CreateDepartmentResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	deptId, err := s.departments.Create(ctx, nil, domain.CreateDepartmentInput{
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

	return &CreateDepartmentResponse{DepartmentID: deptId}, nil
}

type GetDepartmentInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
}

// swagger:response getDepartmentResponseForOrgAdmin
type getDepartmentResponseWrapper struct {
	// in: body
	Body GetDepartmentResponse
}

// swagger:model GetDepartmentResponseForOrgAdmin
type GetDepartmentResponse struct {
	Department *domain.Department `json:"department"`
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

// swagger:response getManyDepartmentsResponseForOrgAdmin
type getManyDepartmentsResponseWrapper struct {
	// in: body
	Body GetManyDepartmentsResponse
}

// swagger:model GetManyDepartmentsResponseForOrgAdmin
type GetManyDepartmentsResponse struct {
	Departments []*domain.Department `json:"departments"`
}

func (s *service) GetManyDepartments(ctx context.Context, input GetManyDepartmentsInput) (*GetManyDepartmentsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	deps, err := s.departments.GetMany(ctx, domain.GetManyDepartmentsInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return &GetManyDepartmentsResponse{Departments: deps}, nil
}

// swagger:parameters setDepartmentStatus
type setDepartmentStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetDepartmentStatusParams
}

// swagger:model
type SetDepartmentStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetDepartmentStatusInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
	IsActive       bool   `json:"is_active"`
}

func (s *service) SetDepartmentStatus(ctx context.Context, input SetDepartmentStatusInput) error {
	org, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.DepartmentID})
	if err != nil {
		return err
	}

	dep, err := s.getDepartment(ctx, getDepartmentInput{
		DepartmentID:   input.DepartmentID,
		OrganizationID: input.OrganizationID,
	})
	if err != nil {
		return err
	}

	if input.IsActive == dep.IsActive {
		return nil
	}

	if input.IsActive != org.IsActive {
		return herodot.ErrConflict.WithReason("ORG-ADMIN: Department status will conflict with organization status")
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.departments.UpdateStatus(ctx, tx, domain.SetDepartmentStatusInput{
			DepartmentID: input.DepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorDepartments.UpdateStatus(ctx, tx, domain.SetDoctorDepartmentStatusInput{
			DepartmentID: input.DepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorSchedule.UpdateStatus(ctx, tx, domain.SetScheduleStatusInput{
			DepartmentID: input.DepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.UpdateStatus(ctx, tx, domain.SetAppointmentStatusInput{
			DepartmentID: input.DepartmentID,
			IsOnSchedule: input.IsActive,
			DateAndTime:  time.Now(),
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

// swagger:parameters updateDepartment
type updateDepartmentParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateDepartmentParams
}

// swagger:model
type UpdateDepartmentParams struct {
	Name string `json:"name"`
	Code string `json:"code"`
}

type UpdateDepartmentInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
	Name           string `json:"name"`
	Code           string `json:"code"`
}

func (s *service) UpdateDepartment(ctx context.Context, input UpdateDepartmentInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{
		DepartmentID:   input.DepartmentID,
		OrganizationID: input.OrganizationID,
	})
	if err != nil {
		return err
	}

	return s.departments.Update(ctx, domain.UpdateDepartmentInput{
		DepartmentID: input.DepartmentID,
		Name:         input.Name,
		Code:         input.Code,
	})
}

type DeleteDepartmentInput struct {
	OrganizationID string `json:"organization_id"`
	DepartmentID   string `json:"department_id"`
}

func (s *service) DeleteDepartment(ctx context.Context, input DeleteDepartmentInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{
		DepartmentID:   input.DepartmentID,
		OrganizationID: input.OrganizationID,
	})
	if err != nil {
		return err
	}

	return s.departments.Delete(ctx, domain.DeleteDepartmentInput{DepartmentID: input.DepartmentID})
}
