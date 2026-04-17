package mydeptsched

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptsched/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptsched/domain"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
)

type Service interface {
	GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error)
}

type service struct {
	departments       domain.DepartmentsRepository
	schedule          domain.ScheduleRepository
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
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.schedule = adapters.NewScheduleRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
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
		DepartmentID: dep.ID,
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

type GetManyScheduleInput struct {
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyScheduleResponseForDeptAdmin
type getManyScheduleResponseWrapper struct {
	// in: body
	Body GetManyScheduleResponse
}

// swagger:model GetManyScheduleResponseForDeptAdmin
type GetManyScheduleResponse struct {
	DoctorsSchedule []*domain.Schedule `json:"schedule"`
}

func (s *service) GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error) {
	_, err := s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	schedule, err := s.schedule.GetMany(ctx, domain.GetManyScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		OrderBy:            "ds.weekday ASC, ds.start_time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyScheduleResponse{DoctorsSchedule: schedule}, nil
}
