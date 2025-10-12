package appointments

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/appointments/domain"
)

type Service interface {
	GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error)
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error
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

/*
func WithPostgres(pg *pgxpool.Pool) option {
	return func(d *service) {
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}
*/

type GetManyAppointmentsInput struct {
	UserID string `json:"user_id"`
}

type GetManyAppointmentsResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error) {
	appointments, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{})
	if err != nil {
		return nil, err
	}

	return &GetManyAppointmentsResponse{Appointments: appointments}, nil
}

type GetAppointmentInput struct {
	ID string `json:"id"`
}

type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	appointment, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentResponse{Appointment: appointment}, nil
}

type DeleteAppointmentInput struct {
	ID string `json:"id"`
}

func (s *service) DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error {
	_, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{})
	if err != nil {
		return err
	}

	if err := s.appointments.Delete(ctx, domain.DeleteAppointmentInput{}); err != nil {
		return err
	}

	return nil
}
