package docschedule

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/docschedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/docschedule/domain"
)

type Service interface {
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

type GetManyDoctorsScheduleInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger-ui:response getManyDoctorsScheduleResponse
type getManyDoctorsScheduleResponseWrapper struct {
	// in: body
	Body GetManyDoctorsScheduleResponse
}

// swagger-ui:model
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
