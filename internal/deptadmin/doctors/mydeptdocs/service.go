package mydeptdocs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error)
	DeleteDoctorDepartment(ctx context.Context, input DeleteDoctorDepartmentInput) error
	SetDoctorDepartmentActiveStatus(ctx context.Context, input SetDoctorDepartmentActiveStatusInput) error
}

type service struct {
	pg                *pgxpool.Pool
	doctorDepartments domain.DoctorDepartmentsRepository
	departments       domain.DepartmentsRepository
	schedule          domain.ScheduleRepository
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
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.schedule = adapters.NewScheduleRepositoryPg(pg)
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

type getDoctorDepartmentInput struct {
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

	return doc, nil
}

type GetDoctorDepartmentInput struct {
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDoctorDepartmentResponseForDeptAdmin
type getDoctorResponseWrapper struct {
	// in: body
	Body GetDoctorDepartmentResponse
}

// swagger:model GetDoctorDepartmentResponseForDeptAdmin
type GetDoctorDepartmentResponse struct {
	DoctorDepartment *docdepts.DoctorDepartment `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	_, err := s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

type GetManyDoctorDepartmentsInput struct {
	DepartmentID string `json:"department_id"`
}

// swagger:response getManyDoctorDepartmentsResponseForDeptAdmin
type getManyDoctorsResponseWrapper struct {
	// in: body
	Body GetManyDoctorDepartmentsResponse
}

// swagger:model GetManyDoctorDepartmentsResponseForDeptAdmin
type GetManyDoctorDepartmentsResponse struct {
	DoctorDepartments []*docdepts.DoctorDepartment `json:"doctor_departments"`
}

func (s *service) GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error) {
	_, err := s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	docDeps, err := s.doctorDepartments.GetMany(ctx, domain.GetManyDoctorDepartmentsInput{
		DepartmentID: input.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorDepartmentsResponse{DoctorDepartments: docDeps}, nil
}

type DeleteDoctorDepartmentInput struct {
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) DeleteDoctorDepartment(ctx context.Context, input DeleteDoctorDepartmentInput) error {
	_, err := s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	if docDep.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return domain.ErrInvalidUpdOrPatchAttempt
	}

	return s.doctorDepartments.Delete(ctx, domain.DeleteDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
}

// swagger:parameters setDoctorDepartmentActiveStatusForDeptAdmin
type setDoctorDepartmentActiveStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetDoctorDepartmentActiveStatusParams
}

// swagger:model
type SetDoctorDepartmentActiveStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetDoctorDepartmentActiveStatusInput struct {
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	IsActive           bool   `json:"is_active"`
}

func (s *service) SetDoctorDepartmentActiveStatus(ctx context.Context, input SetDoctorDepartmentActiveStatusInput) error {
	_, err := s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return err
	}

	if !docDep.IsEnabled {
		return domain.ErrDocDeptParentsInactive
	}
	if docDep.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return domain.ErrInvalidUpdOrPatchAttempt
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.doctorDepartments.SetActiveStatus(ctx, tx, domain.SetDoctorDepartmentActiveStatusInput{
			DoctorDepartmentID: input.DoctorDepartmentID,
			IsActive:           input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.schedule.SetEnabledStatus(ctx, tx, domain.SetScheduleEnabledStatusInput{
			DoctorDepartmentID: input.DoctorDepartmentID,
			IsEnabled:          input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.SetEnabledStatus(ctx, tx, domain.SetAppointmentEnabledStatusInput{
			DoctorDepartmentID: input.DoctorDepartmentID,
			IsEnabled:          input.IsActive,
			FromDateAndTime:    time.Now(),
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}
