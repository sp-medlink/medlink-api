package mydeptdocs

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptdocs/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error)
	GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error)
	SetDoctorDepartmentActiveStatus(ctx context.Context, input SetDoctorDepartmentActiveStatusInput) error
}

type service struct {
	pg                *pgxpool.Pool
	doctorDepartments domain.DoctorDepartmentsRepository
	appointments      domain.AppointmentsRepository
	doctorsSchedule   domain.ScheduleRepository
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
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
		d.doctorsSchedule = adapters.NewScheduleRepositoryPg(pg)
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

type GetDoctorDepartmentInput struct {
	MyDoctorDepartmentID string `json:"my_doctor_department_id"`
	DoctorDepartmentID   string `json:"doctor_department_id"`
}

// swagger:response getDoctorDepartmentResponseForDeptAdmin
type getDoctorResponseWrapper struct {
	// in: body
	Body GetDoctorDepartmentResponse
}

// swagger:model GetDoctorDepartmentResponseForDeptAdmin
type GetDoctorDepartmentResponse struct {
	DoctorDepartment *domain.DoctorDepartment `json:"doctor_department"`
}

func (s *service) GetDoctorDepartment(ctx context.Context, input GetDoctorDepartmentInput) (*GetDoctorDepartmentResponse, error) {
	myDocDep, err := s.getMyDoctorDepartment(ctx, getMyDoctorDepartmentInput{
		DoctorDepartmentID: input.MyDoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DepartmentID:       myDocDep.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorDepartmentResponse{DoctorDepartment: docDep}, nil
}

type GetManyDoctorDepartmentsInput struct {
	MyDoctorDepartmentID string `json:"my_doctor_department_id"`
}

// swagger:response getManyDoctorDepartmentsResponseForDeptAdmin
type getManyDoctorsResponseWrapper struct {
	// in: body
	Body GetManyDoctorDepartmentsResponse
}

// swagger:model GetManyDoctorDepartmentsResponseForDeptAdmin
type GetManyDoctorDepartmentsResponse struct {
	DoctorDepartments []*domain.DoctorDepartment `json:"doctor_departments"`
}

func (s *service) GetManyDoctorDepartments(ctx context.Context, input GetManyDoctorDepartmentsInput) (*GetManyDoctorDepartmentsResponse, error) {
	myDocDep, err := s.getMyDoctorDepartment(ctx, getMyDoctorDepartmentInput{
		DoctorDepartmentID: input.MyDoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	docDeps, err := s.doctorDepartments.GetMany(ctx, domain.GetManyDoctorDepartmentsInput{
		DepartmentID: myDocDep.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorDepartmentsResponse{DoctorDepartments: docDeps}, nil
}

// swagger:parameters setDoctorDepartmentActiveStatusForDeptAdmin
type setDoctorDepartmentActiveStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetDoctorDepartmentActiveStatusParams
}

// swagger:model SetDoctorDepartmentActiveStatusParamsForDeptAdmin
type SetDoctorDepartmentActiveStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetDoctorDepartmentActiveStatusInput struct {
	MyDoctorDepartmentID string `json:"my_doctor_department_id"`
	DoctorDepartmentID   string `json:"doctor_department_id"`
	IsActive             bool   `json:"is_active"`
}

func (s *service) SetDoctorDepartmentActiveStatus(ctx context.Context, input SetDoctorDepartmentActiveStatusInput) error {
	myDocDep, err := s.getMyDoctorDepartment(ctx, getMyDoctorDepartmentInput{
		DoctorDepartmentID: input.MyDoctorDepartmentID,
	})
	if err != nil {
		return err
	}

	docDep, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DepartmentID:       myDocDep.DepartmentID,
	})
	if err != nil {
		return err
	}

	if docDep.IsActive == input.IsActive {
		return nil
	}

	if input.IsActive != docDep.DepartmentIsActive || input.IsActive != docDep.OrganizationIsActive {
		return herodot.ErrConflict.WithReason("DEPT-ADMIN: DoctorDepartment status will conflict with department/organization status")
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.doctorDepartments.UpdateActiveStatus(ctx, tx, domain.SetDoctorDepartmentActiveStatusInput{
			DoctorDepartmentID: input.MyDoctorDepartmentID,
			IsActive:           input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorsSchedule.UpdateStatus(ctx, tx, domain.SetScheduleStatusInput{
			DoctorDepartmentID: input.MyDoctorDepartmentID,
			IsActive:           input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.UpdateStatus(ctx, tx, domain.SetAppointmentStatusInput{
			DoctorDepartmentID: input.MyDoctorDepartmentID,
			IsOnSchedule:       input.IsActive,
			DateAndTime:        time.Now(),
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}
