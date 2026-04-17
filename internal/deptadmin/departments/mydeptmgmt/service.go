package mydeptmgmt

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error)
	UpdateDepartment(ctx context.Context, input UpdateDepartmentInput) error
	SetDepartmentActiveStatus(ctx context.Context, input SetDepartmentActiveStatusInput) error
}

type service struct {
	pg                *pgxpool.Pool
	departments       domain.DepartmentsRepository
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
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.doctorSchedule = adapters.NewScheduleRepositoryPg(pg)
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
	}
}

type getDepartmentInput struct {
	DepartmentID string `json:"department_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*departments.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	myDocDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{
		DoctorID:     authdoc.GetCurrentDoctorID(ctx),
		DepartmentID: input.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	if !myDocDep.IsDeptAdmin || !myDocDep.IsActive {
		return nil, docdepts.ErrIsNotDeptAdmin
	}

	return dep, nil
}

type GetDepartmentInput struct {
	DepartmentID string `json:"department_id"`
}

// swagger:response getDepartmentResponseForDeptAdmin
type getDepartmentResponseWrapper struct {
	// in: body
	Body GetDepartmentResponse
}

// swagger:model GetDepartmentResponseForDeptAdmin
type GetDepartmentResponse struct {
	Department *departments.Department `json:"department"`
}

func (s *service) GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error) {
	dep, err := s.getDepartment(ctx, getDepartmentInput{
		DepartmentID: input.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetDepartmentResponse{Department: dep}, nil
}

// swagger:parameters updateDepartmentForDeptAdmin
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
	DepartmentID string `json:"department_id"`
	Name         string `json:"name"`
	Code         string `json:"code"`
}

func (s *service) UpdateDepartment(ctx context.Context, input UpdateDepartmentInput) error {
	_, err := s.getDepartment(ctx, getDepartmentInput{
		DepartmentID: input.DepartmentID,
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

// swagger:parameters setDepartmentStatusForDeptAdmin
type setDepartmentStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetDepartmentStatusParams
}

// swagger:model
type SetDepartmentStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetDepartmentActiveStatusInput struct {
	DepartmentID string `json:"department_id"`
	IsActive     bool   `json:"is_active"`
}

func (s *service) SetDepartmentActiveStatus(ctx context.Context, input SetDepartmentActiveStatusInput) error {
	dep, err := s.getDepartment(ctx, getDepartmentInput{
		DepartmentID: input.DepartmentID,
	})
	if err != nil {
		return err
	}

	if !dep.IsEnabled {
		return domain.ErrDeptParentsInactive
	}

	if input.IsActive == dep.IsActive {
		return nil
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.departments.SetActiveStatus(ctx, tx, domain.SetDepartmentActiveStatusInput{
			DepartmentID: input.DepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorDepartments.SetEnabledStatus(ctx, tx, domain.SetDoctorDepartmentEnabledStatusInput{
			DepartmentID: input.DepartmentID,
			IsEnabled:    input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorSchedule.SetEnabledStatus(ctx, tx, domain.SetScheduleEnabledStatusInput{
			DepartmentID: input.DepartmentID,
			IsEnabled:    input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.SetEnabledStatus(ctx, tx, domain.SetAppointmentEnabledStatusInput{
			DepartmentID:    input.DepartmentID,
			IsEnabled:       input.IsActive,
			FromDateAndTime: time.Now(),
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}
