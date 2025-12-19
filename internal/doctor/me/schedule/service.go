package schedule

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/schedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/schedule/domain"
)

type Service interface {
	CreateSchedule(ctx context.Context, input CreateScheduleInput) error
	GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error)
	UpdateSchedule(ctx context.Context, input UpdateScheduleInput) error
	DeleteSchedule(ctx context.Context, input DeleteScheduleInput) error
	SetScheduleStatus(ctx context.Context, input SetScheduleStatusInput) error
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

	if !docDep.IsActive {
		return nil, domain.ErrDocDepNotFound
	}

	return docDep, nil
}

type getScheduleInput struct {
	ScheduleID         string `json:"schedule_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getSchedule(ctx context.Context, input getScheduleInput) (*domain.Schedule, error) {
	schedule, err := s.schedule.GetOne(ctx, domain.GetScheduleInput{ScheduleID: input.ScheduleID})
	if err != nil {
		return nil, err
	}

	if schedule.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain.ErrScheduleNotFound
	}

	return schedule, nil
}

// swagger:parameters createSchedule
type createScheduleParamsWrapper struct {
	// in: body
	// required: true
	Body CreateScheduleParams
}

// swagger:model
type CreateScheduleParams struct {
	Weekday   int    `json:"weekday"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type CreateScheduleInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	Weekday            int    `json:"weekday"`
	StartTime          string `json:"start_time"`
	EndTime            string `json:"end_time"`
}

func (s *service) CreateSchedule(ctx context.Context, input CreateScheduleInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	if err := s.schedule.Create(ctx, nil, domain.CreateScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Weekday:            input.Weekday,
		StartTime:          input.StartTime,
		EndTime:            input.EndTime,
	}); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return domain.ErrScheduleExists
			}
		}

		return err
	}

	return nil
}

type GetManyScheduleInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyScheduleResponseForDoctor
type getManyScheduleResponseWrapper struct {
	// in: body
	Body GetManyScheduleResponse
}

// swagger:model GetManyScheduleResponseForDoctor
type GetManyScheduleResponse struct {
	DoctorsSchedule []*domain.Schedule `json:"schedule"`
}

func (s *service) GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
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

// swagger:parameters updateSchedule
type updateScheduleParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateScheduleParams
}

// swagger:model
type UpdateScheduleParams struct {
	Weekday   int    `json:"weekday"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type UpdateScheduleInput struct {
	ScheduleID         string `json:"schedule_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	Weekday            int    `json:"weekday"`
	StartTime          string `json:"start_time"`
	EndTime            string `json:"end_time"`
}

func (s *service) UpdateSchedule(ctx context.Context, input UpdateScheduleInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	_, err = s.getSchedule(ctx, getScheduleInput{ScheduleID: input.ScheduleID, DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	return s.schedule.Update(ctx, domain.UpdateScheduleInput{
		ScheduleID: input.ScheduleID,
		Weekday:    input.Weekday,
		StartTime:  input.StartTime,
		EndTime:    input.EndTime,
	})
}

type DeleteScheduleInput struct {
	ScheduleID         string `json:"schedule_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) DeleteSchedule(ctx context.Context, input DeleteScheduleInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	_, err = s.getSchedule(ctx, getScheduleInput{ScheduleID: input.ScheduleID, DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	return s.schedule.Delete(ctx, domain.DeleteScheduleInput{
		ScheduleID: input.ScheduleID,
	})
}

// swagger:parameters setScheduleStatus
type setScheduleStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetScheduleStatusParams
}

// swagger:model
type SetScheduleStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetScheduleStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	ScheduleID         string `json:"schedule_id"`
	IsActive           bool   `json:"is_active"`
}

func (s *service) SetScheduleStatus(ctx context.Context, input SetScheduleStatusInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	schedule, err := s.getSchedule(ctx, getScheduleInput{ScheduleID: input.ScheduleID, DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	if schedule.IsActive == input.IsActive {
		return nil
	}

	if input.IsActive != schedule.DoctorDepartmentIsActive || input.IsActive != schedule.DepartmentIsActive || input.IsActive != schedule.OrganizationIsActive {
		return herodot.ErrConflict.WithReason("DOCTOR: Schedule status will conflict with doctorDepartment/department/organization status")
	}

	return s.schedule.UpdateStatus(ctx, nil, domain.SetScheduleStatusInput{
		ScheduleID: input.ScheduleID,
		IsActive:   input.IsActive,
	})
}
