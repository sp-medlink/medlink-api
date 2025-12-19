package apptmgmt

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	adapters2 "github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/doctor/me/apptmgmt/domain"
)

type Service interface {
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error)
	SetAppointmentStatus(ctx context.Context, input SetAppointmentStatusInput) error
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

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*domain2.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain2.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain2.ErrDocDepNotFound
	}

	if !docDep.IsActive {
		return nil, domain2.ErrDocDepNotFound
	}

	return docDep, nil
}

type getAppointmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain2.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain2.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain2.ErrApptNotFound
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
	Appointment *domain2.Appointment `json:"appointment"`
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

	return &GetAppointmentResponse{Appointment: appt}, nil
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
	Appointments []*domain2.Appointment `json:"appointments"`
}

func (s *service) GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	// TODO: filter by date_from & date_to
	appts, err := s.appointments.GetMany(ctx, domain2.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DateFrom:           input.DateFrom,
		DateTo:             input.DateTo,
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

type SetAppointmentStatusInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
	IsOnSchedule       bool   `json:"is_on_schedule"`
}

func (s *service) SetAppointmentStatus(ctx context.Context, input SetAppointmentStatusInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
	if err != nil {
		return err
	}

	if appt.IsOnSchedule == input.IsOnSchedule {
		return herodot.ErrConflict.WithReason("Messages already has the given status")
	}

	return s.appointments.Update(ctx, domain2.UpdateAppointmentInput{
		AppointmentID: input.AppointmentID,
		IsOnSchedule:  input.IsOnSchedule,
	})
}
