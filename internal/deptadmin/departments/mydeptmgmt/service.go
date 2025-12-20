package mydeptmgmt

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/departments/mydeptmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error)
	UpdateDepartment(ctx context.Context, input UpdateDepartmentInput) error
	SetDepartmentStatus(ctx context.Context, input SetDepartmentStatusInput) error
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

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*domain.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrDocDepNotFound
	}

	if !docDep.IsDeptAdmin {
		return nil, herodot.ErrForbidden.WithReason("DEPT-ADMIN: Only department admins can perform this action")
	}

	return docDep, nil
}

type GetDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDepartmentResponseForDeptAdmin
type getDepartmentResponseWrapper struct {
	// in: body
	Body GetDepartmentResponse
}

// swagger:model GetDepartmentResponseForDeptAdmin
type GetDepartmentResponse struct {
	Department *domain.Department `json:"department"`
}

func (s *service) GetDepartment(ctx context.Context, input GetDepartmentInput) (*GetDepartmentResponse, error) {
	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: docDep.DepartmentID})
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
	DoctorDepartmentID string `json:"doctor_department_id"`
	Name               string `json:"name"`
	Code               string `json:"code"`
}

func (s *service) UpdateDepartment(ctx context.Context, input UpdateDepartmentInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	return s.departments.Update(ctx, domain.UpdateDepartmentInput{
		DepartmentID: input.DoctorDepartmentID,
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

type SetDepartmentStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	IsActive           bool   `json:"is_active"`
}

func (s *service) SetDepartmentStatus(ctx context.Context, input SetDepartmentStatusInput) error {
	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: docDep.DepartmentID})
	if err != nil {
		return err
	}

	if input.IsActive == dep.IsActive {
		return nil
	}

	if input.IsActive != dep.OrganizationIsActive {
		return herodot.ErrConflict.WithReason("DEPT-ADMIN: Department status will conflict with organization status")
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.departments.UpdateStatus(ctx, tx, domain.SetDepartmentStatusInput{
			DepartmentID: input.DoctorDepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorDepartments.UpdateStatus(ctx, tx, domain.SetDoctorDepartmentStatusInput{
			DepartmentID: input.DoctorDepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorSchedule.UpdateStatus(ctx, tx, domain.SetScheduleStatusInput{
			DepartmentID: input.DoctorDepartmentID,
			IsActive:     input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.UpdateStatus(ctx, tx, domain.SetAppointmentStatusInput{
			DepartmentID: input.DoctorDepartmentID,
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
