package mydocschedule

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydocschedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydocschedule/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
)

type Service interface {
	GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error)
}

type service struct {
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
		d.schedule = adapters.NewScheduleRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
	}
}

type getMyDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getMyDoctorDepartment(ctx context.Context, input getMyDoctorDepartmentInput) (*domain.DoctorDepartment, error) {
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

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	DepartmentID       string `json:"department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*domain.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DepartmentID != input.DepartmentID {
		return nil, domain.ErrDocDepNotFound
	}

	return docDep, nil
}

type GetManyScheduleInput struct {
	MyDoctorDepartmentID string `json:"my_doctor_department_id"`
	DoctorDepartmentID   string `json:"doctor_department_id"`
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
	myDocDep, err := s.getMyDoctorDepartment(ctx, getMyDoctorDepartmentInput{
		DoctorDepartmentID: input.MyDoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DepartmentID:       myDocDep.DepartmentID,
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
