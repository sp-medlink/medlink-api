package apptmgmt

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/domain"
)

type Service interface {
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error)
	SetAppointmentActiveStatus(ctx context.Context, input SetAppointmentActiveStatusInput) error
}

type service struct {
	appointments      domain.AppointmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
	users             domain.UsersRepository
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
		d.users = adapters.NewUsersRepositoryPg(pg)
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

	return docDep, nil
}

type getAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain.ErrApptNotFound
	}

	return appt, nil
}

type GetAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getAppointmentResponseForDoctor
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger:model GetAppointmentResponseForDoctor
type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
	Patient     *domain.User        `json:"patient"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetOne(ctx, domain.GetUserInput{UserID: appt.PatientUserID})

	return &GetAppointmentResponse{Appointment: appt, Patient: user}, nil
}

// swagger:parameters getManyAppointments
type getManyAppointmentsQueryParams struct {
	// Start date (YYYY-MM-DD)
	//
	// in: query
	DateFrom string `json:"date_from"`

	// End date (YYYY-MM-DD)
	//
	// in: query
	DateTo string `json:"date_to"`
}

type GetManyAppointmentsInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	DateFrom           string `json:"date_from"`
	DateTo             string `json:"date_to"`
}

// swagger:response getManyAppointmentsResponseForDoctor
type getManyAppointmentsResponseWrapper struct {
	// in: body
	Body GetManyAppointmentsResponse
}

// swagger:model GetManyAppointmentsResponseForDoctor
type GetManyAppointmentsResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DateFrom:           input.DateFrom,
		DateTo:             input.DateTo,
		OrderBy:            "a.date ASC, a.time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyAppointmentsResponse{Appointments: appts}, nil
}

// swagger:parameters setAppointmentStatus
type setAppointmentStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetAppointmentStatusParams
}

// swagger:model
type SetAppointmentStatusParams struct {
	IsOnSchedule bool `json:"is_on_schedule"`
}

type SetAppointmentActiveStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	IsOnSchedule       bool   `json:"is_on_schedule"`
}

func (s *service) SetAppointmentActiveStatus(ctx context.Context, input SetAppointmentActiveStatusInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if appt.IsOnSchedule == input.IsOnSchedule {
		return nil
	}

	if !appt.IsEnabled {
		return domain.ErrParentsInactive
	}

	return s.appointments.SetStatus(ctx, domain.SetAppointmentStatusInput{
		AppointmentID: input.AppointmentID,
		IsOnSchedule:  input.IsOnSchedule,
	})
}
