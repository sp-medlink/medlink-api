package docappts

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/docappts/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/docappts/domain"
)

type Service interface {
	GetDoctorAppointmentsFromToday(ctx context.Context, input GetDoctorAppointmentsFromTodayInput) (*GetDoctorAppointmentsFromTodayResponse, error)
}

type service struct {
	appointments domain.AppointmentsRepository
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
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
	}
}

type GetDoctorAppointmentsFromTodayInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger-ui:response getDoctorAppointmentsFromTodayResponse
type getDoctorAppointmentsFromTodayResponseWrapper struct {
	// in: body
	Body GetDoctorAppointmentsFromTodayResponse
}

// swagger-ui:model
type GetDoctorAppointmentsFromTodayResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetDoctorAppointmentsFromToday(ctx context.Context, input GetDoctorAppointmentsFromTodayInput) (*GetDoctorAppointmentsFromTodayResponse, error) {
	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Date:               time.Now(),
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorAppointmentsFromTodayResponse{Appointments: appts}, nil
}
