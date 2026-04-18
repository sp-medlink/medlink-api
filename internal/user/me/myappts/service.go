package myappts

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/myappts/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
	"github.com/sp-medlink/medlink-api/pkg/livekit"
)

type Service interface {
	CreateAppointment(ctx context.Context, input CreateAppointmentInput) (*CreateAppointmentResponse, error)
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error)
	UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error
	DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error
	GetVCToken(ctx context.Context, input GetVCTokenInput) (*GetVCTokenResponse, error)
}

type service struct {
	appointments      domain.AppointmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
	LKClient          *livekit.Client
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
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
	}
}

func WithLivekit(client *livekit.Client) option {
	return func(d *service) {
		d.LKClient = client
	}
}

type getAppointmentInput struct {
	UserID        string `json:"user_id"`
	AppointmentID string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.UserID != input.UserID {
		return nil, domain.ErrApptNotFound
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
	IsOnline           bool   `json:"is_online"`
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
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrInvalidApptAttempt
	}
	if !docDep.IsActive || !docDep.IsEnabled {
		return nil, docdepts.ErrDocDepNotFound
	}

	apptId, err := s.appointments.Create(ctx, domain.CreateAppointmentInput{
		UserID:             auth.GetCurrentUser(ctx).ID,
		DoctorDepartmentID: input.DoctorDepartmentID,
		Date:               input.Date,
		Time:               input.Time,
		IsOnline:           input.IsOnline,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrApptExists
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
	Appointment *domain.Appointment `json:"appointment"`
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
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetAppointmentsHistory(ctx context.Context) (*GetAppointmentsHistoryResponse, error) {
	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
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
	Date     string `json:"date"`
	Time     string `json:"time"`
	IsOnline bool   `json:"is_online"`
}

type UpdateAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
	Date          string `json:"date"`
	Time          string `json:"time"`
	IsOnline      bool   `json:"is_online"`
}

func (s *service) UpdateAppointment(ctx context.Context, input UpdateAppointmentInput) error {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if !appt.IsEnabled {
		return domain.ErrApptParentsInactive
	}
	if !appt.IsOnSchedule {
		return domain.ErrApptInactive
	}

	return s.appointments.Update(ctx, domain.UpdateAppointmentInput{
		AppointmentID: input.AppointmentID,
		Date:          input.Date,
		Time:          input.Time,
		IsOnline:      input.IsOnline,
	})
}

type DeleteAppointmentInput struct {
	AppointmentID string `json:"appointment_id"`
}

func (s *service) DeleteAppointment(ctx context.Context, input DeleteAppointmentInput) error {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if !appt.IsEnabled {
		return domain.ErrApptParentsInactive
	}
	if !appt.IsOnSchedule {
		return domain.ErrApptInactive
	}

	return s.appointments.Delete(ctx, domain.DeleteAppointmentInput{AppointmentID: input.AppointmentID})
}

type GetVCTokenInput struct {
	AppointmentID string `json:"appointment_id"`
}

// swagger:response getVCTokenResponseForUser
type getVCTokenResponseWrapper struct {
	// in: body
	Body GetVCTokenResponse
}

// swagger:model GetVCTokenResponseForUser
type GetVCTokenResponse struct {
	Token string `json:"token"`
	URL   string `json:"url"`
}

func (s *service) GetVCToken(ctx context.Context, input GetVCTokenInput) (*GetVCTokenResponse, error) {
	appt, err := s.getAppointment(ctx, getAppointmentInput{UserID: auth.GetCurrentUser(ctx).ID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if !appt.IsOnline {
		return nil, domain.ErrApptNotOnline
	}

	if !appt.IsEnabled {
		return nil, domain.ErrApptParentsInactive
	}
	if !appt.IsOnSchedule {
		return nil, domain.ErrApptInactive
	}

	docDept, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: appt.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	user := auth.GetCurrentUser(ctx)
	token, err := s.LKClient.GenerateToken(livekit.GenerateTokenInput{
		AppointmentID: input.AppointmentID,
		User: &livekit.UserData{
			UserID:    user.ID,
			FirstName: user.FirstName,
			LastName:  user.LastName,
		},
		Duration: time.Duration(docDept.ApptDurationInMinutes) * time.Minute,
	})

	return &GetVCTokenResponse{Token: token, URL: s.LKClient.URL}, nil
}
