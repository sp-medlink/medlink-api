package mydeptappts

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptappts/adapters"
	"github.com/sp-medlink/medlink-api/internal/deptadmin/doctors/mydeptappts/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
)

type Service interface {
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error)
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

type getMyDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getMyDoctorDepartment(ctx context.Context, input getMyDoctorDepartmentInput) (*domain.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrDocDepNotFound
	}

	if !docDep.IsDeptAdmin {
		return nil, herodot.ErrForbidden.WithReason("DEPT-ADMIN: Only department admins can perform this action")
	}

	return docDep, nil
}

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	DepartmentID       string `json:"department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*domain.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DepartmentID != input.DepartmentID {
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
	MyDoctorDepartmentID string `json:"my_doctor_department_id"`
	DoctorDepartmentID   string `json:"doctor_department_id"`
	AppointmentID        string `json:"appointment_id"`
}

// swagger:response getAppointmentResponseForDeptAdmin
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger:model GetAppointmentResponseForDeptAdmin
type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
	Patient     *domain.User        `json:"patient"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	myDocDep, err := s.getMyDoctorDepartment(ctx, getMyDoctorDepartmentInput{
		DoctorDepartmentID: input.MyDoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DepartmentID:       myDocDep.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{DoctorDepartmentID: input.DoctorDepartmentID, AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetOne(ctx, domain.GetUserInput{UserID: appt.PatientID})

	return &GetAppointmentResponse{Appointment: appt, Patient: user}, nil
}

type GetManyAppointmentsInput struct {
	MyDoctorDepartmentID string `json:"my_doctor_department_id"`
	DoctorDepartmentID   string `json:"doctor_department_id"`
	DateFrom             string `json:"date_from"`
	DateTo               string `json:"date_to"`
}

// swagger:response getManyAppointmentsResponseForDeptAdmin
type getManyAppointmentsResponseWrapper struct {
	// in: body
	Body GetManyAppointmentsResponse
}

// swagger:model GetManyAppointmentsResponseForDeptAdmin
type GetManyAppointmentsResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error) {
	myDocDep, err := s.getMyDoctorDepartment(ctx, getMyDoctorDepartmentInput{
		DoctorDepartmentID: input.MyDoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DepartmentID:       myDocDep.DepartmentID,
	})
	if err != nil {
		return nil, err
	}

	// TODO: filter by date_from & date_to
	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DateFrom:           input.DateFrom,
		DateTo:             input.DateTo,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyAppointmentsResponse{Appointments: appts}, nil
}
