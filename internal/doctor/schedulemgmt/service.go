package schedulemgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/schedulemgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/schedulemgmt/domain"
)

type Service interface {
	CreateDoctorSchedule(ctx context.Context, input CreateDoctorScheduleInput) (*CreateDoctorScheduleResponse, error)
	GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error)
}

type service struct {
	doctorsSchedule domain.DoctorsScheduleRepository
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
		d.doctorsSchedule = adapters.NewDoctorsScheduleRepositoryPg(pg)
	}
}

// swagger:parameters createDoctorSchedule
type createDoctorScheduleParamsWrapper struct {
	// in: body
	// required: true
	Body CreateDoctorScheduleParams
}

// swagger:model
type CreateDoctorScheduleParams struct {
	Weekday   int    `json:"weekday"`
	StartTime string `json:"start_time"`
	EndTime   string `json:"end_time"`
}

type CreateDoctorScheduleInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	Weekday            int    `json:"weekday"`
	StartTime          string `json:"start_time"`
	EndTime            string `json:"end_time"`
}

// swagger:response createDoctorScheduleResponse
type createDoctorScheduleResponseWrapper struct {
	// in: body
	Body CreateDoctorScheduleResponse
}

// swagger:model
type CreateDoctorScheduleResponse struct {
	DoctorScheduleID string `json:"doctor_schedule_id"`
}

func (s *service) CreateDoctorSchedule(ctx context.Context, input CreateDoctorScheduleInput) (*CreateDoctorScheduleResponse, error) {
	scheduleId, err := s.doctorsSchedule.Create(ctx, nil, domain.CreateDoctorScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Weekday:            input.Weekday,
		StartTime:          input.StartTime,
		EndTime:            input.EndTime,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrScheduleExists
			}
		}

		return nil, err
	}

	return &CreateDoctorScheduleResponse{DoctorScheduleID: scheduleId}, nil
}

type GetManyDoctorsScheduleInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyDoctorsSchedule
type getManyDoctorsScheduleResponseWrapper struct {
	// in: body
	Body GetManyDoctorsScheduleResponse
}

// swagger:model
type GetManyDoctorsScheduleResponse struct {
	DoctorsSchedule []*domain.DoctorSchedule `json:"doctors_schedule"`
}

func (s *service) GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error) {
	schedule, err := s.doctorsSchedule.GetMany(ctx, domain.GetManyDoctorsScheduleInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsScheduleResponse{DoctorsSchedule: schedule}, nil
}
