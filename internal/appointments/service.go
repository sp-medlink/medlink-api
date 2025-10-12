package appointments

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/appointments/domain"
)

type Service interface {
	CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error)
	UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error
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

type CreateAppointmentInput struct {
	UserID         string `json:"user_id"`
	OrganizationID string `json:"organization_id"`
	DoctorID       string `json:"doctor_id"`
	Date           string `json:"date"`
	Time           string `json:"time"`
}

type CreateAppointmentResponse struct {
	ID string `json:"id"`
}

func (s *service) CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error) {
	_, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{})
	if err != nil {
		return nil, err
	}

	id, err := s.appointments.Create(ctx, domain.CreateAppointmentInput{})
	if err != nil {
		return nil, err
	}

	return &CreateAppointmentResponse{ID: id}, nil
}

type UpdateAppointmentInput struct {
	ID   string `json:"id"`
	Date string `json:"date"`
	Time string `json:"time"`
}

func (s *service) UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error {
	_, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{})
	if err != nil {
		return err
	}

	if err := s.appointments.Update(ctx, domain.UpdateAppointmentInput{}); err != nil {
		return err
	}

	return nil
}
