package schedule

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/schedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/schedule/domain"
)

type Service interface {
	CreateSchedule(ctx context.Context, input CreateScheduleInput) error
	GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error)
}

type service struct {
	schedule domain.ScheduleRepository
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
	}
}

// swagger-ui:parameters createSchedule
type createScheduleParamsWrapper struct {
	// in: body
	// required: true
	Body CreateScheduleParams
}

// swagger-ui:model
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
	_, err := s.schedule.Create(ctx, nil, domain.CreateScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Weekday:            input.Weekday,
		StartTime:          input.StartTime,
		EndTime:            input.EndTime,
	})
	if err != nil {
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

// swagger-ui:response getManySchedule
type getManyScheduleResponseWrapper struct {
	// in: body
	Body GetManyScheduleResponse
}

// swagger-ui:model DoctorViewPersonalScheduleResponse
type GetManyScheduleResponse struct {
	DoctorsSchedule []*domain.Schedule `json:"schedule"`
}

func (s *service) GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error) {
	schedule, err := s.schedule.GetMany(ctx, domain.GetManyScheduleInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetManyScheduleResponse{DoctorsSchedule: schedule}, nil
}
