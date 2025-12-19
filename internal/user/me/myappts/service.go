package myappts

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	adapters2 "github.com/sp-medlink/medlink-api/internal/user/me/myappts/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/user/me/myappts/domain"
)

type Service interface {
	CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error)
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error)
	UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error
	DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error
}

type service struct {
	appointments      domain2.AppointmentsRepository
	doctorDepartments domain2.DoctorDepartmentsRepository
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
		d.appointments = adapters2.NewAppointmentsRepositoryPg(pg)
		d.doctorDepartments = adapters2.NewDoctorDepartmentsRepositoryPg(pg)
	}
}

type getAppointmentInput struct {
	UserID        string `json:"user_id"`
	AppointmentID string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain2.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain2.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.UserID != input.UserID {
		return nil, domain2.ErrApptNotFound
	}

	return appt, nil
}

// swagger:parameters createAppointment
type createAppointmentParams struct {
	// in: body
	// required: true
	Body CreateAppointmentInput
}

// swagger:model
type CreateAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	Date               string `json:"date"`
	Time               string `json:"time"`
}

// swagger:response createAppointmentResponse
type createAppointmentResponseWrapper struct {
	// in: body
	Body CreateAppointmentResponse
}

// swagger:model
type CreateAppointmentResponse struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain2.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain2.ErrInvalidApptAttempt
	}

	apptId, err := s.appointments.Create(ctx, domain2.CreateAppointmentInput{
		UserID:             auth.GetCurrentUser(ctx).ID,
		DoctorDepartmentID: input.DoctorDepartmentID,
		Date:               input.Date,
		Time:               input.Time,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain2.ErrApptExists
			}
		}

		return nil, err
	}

	return &CreateAppointmentResponse{AppointmentID: apptId}, nil
}

type GetAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

// swagger:response getAppointmentResponseForUser
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger:model GetAppointmentResponseForUser
type GetAppointmentResponse struct {
	Appointment *domain2.Appointment `json:"appointment"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentResponse{Appointment: appt}, nil
}

// swagger:response getAppointmentsHistoryResponse
type getAppointmentsHistoryResponseWrapper struct {
	// in: body
	Body GetAppointmentsHistoryResponse
}

// swagger:model
type GetAppointmentsHistoryResponse struct {
	Appointments []*domain2.Appointment `json:"appointments"`
}

func (s *service) GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error) {
	// TODO:
	// 1) order by appointment date and time
	// 2) get appointments from today (or date_from & date_to)
	appts, err := s.appointments.GetMany(ctx, domain2.GetManyAppointmentsInput{
		UserID:  auth.GetCurrentUser(ctx).ID,
		OrderBy: "a.created_at DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetAppointmentsHistoryResponse{Appointments: appts}, nil
}

// swagger:parameters updateAppointment
type updateAppointmentParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateAppointmentParams
}

// swagger:model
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
	_, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	return s.appointments.Update(ctx, domain2.UpdateAppointmentInput{
		AppointmentID: input.AppointmentID,
		Date:          input.Date,
		Time:          input.Time,
	})
}

type DeleteAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error {
	_, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	return s.appointments.Delete(ctx, domain2.DeleteAppointmentInput{AppointmentID: input.AppointmentID})
}
