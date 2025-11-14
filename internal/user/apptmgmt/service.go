package apptmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/apptmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/apptmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error)
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error)
	UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error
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

func WithPostgres(pg *pgxpool.Pool) option {
	return func(d *service) {
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
	}
}

// swagger-ui:parameters createAppointment
type createAppointmentParams struct {
	// in: body
	// required: true
	Body CreateAppointmentInput
}

// swagger-ui:model
type CreateAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	Date               string `json:"date"`
	Time               string `json:"time"`
}

// swagger-ui:response createAppointmentResponse
type createAppointmentResponseWrapper struct {
	// in: body
	Body CreateAppointmentResponse
}

// swagger-ui:model
type CreateAppointmentResponse struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error) {
	apptId, err := s.appointments.Create(ctx, domain.CreateAppointmentInput{
		UserID:             auth.GetCurrentUser(ctx).ID,
		DoctorDepartmentID: input.DoctorDepartmentID,
		Date:               input.Date,
		Time:               input.Time,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrAppointmentExists
			}
		}

		return nil, err
	}

	return &CreateAppointmentResponse{AppointmentID: apptId}, nil
}

type GetAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

// swagger-ui:response getAppointmentResponse
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger-ui:model GetDoctorAppointmentResponse
type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	appt, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentResponse{Appointment: appt}, nil
}

// swagger-ui:response getAppointmentsHistoryResponse
type getAppointmentsHistoryResponseWrapper struct {
	// in: body
	Body GetAppointmentsHistoryResponse
}

// swagger-ui:model
type GetAppointmentsHistoryResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error) {
	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		UserID:               auth.GetCurrentUser(ctx).ID,
		OrderByCreatedAtDesc: true,
	})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentsHistoryResponse{Appointments: appts}, nil
}

// swagger-ui:parameters updateAppointment
type updateAppointmentParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateAppointmentParams
}

// swagger-ui:model
type UpdateAppointmentParams struct {
	Date string `json:"date"`
	Time string `json:"time"`
}

type UpdateAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
	Date          string `json:"date"`
	Time          string `json:"time"`
}

func (s *service) UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error {
	_, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	return s.appointments.Update(ctx, domain.UpdateAppointmentInput{
		AppointmentID: input.AppointmentID,
		Date:          input.Date,
		Time:          input.Time,
	})
}

type DeleteAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error {
	_, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	return s.appointments.Delete(ctx, domain.DeleteAppointmentInput{AppointmentID: input.AppointmentID})
}
