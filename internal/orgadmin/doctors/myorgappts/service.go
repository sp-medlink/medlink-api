package myorgappts

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgappts/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgappts/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/users"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error)
	GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error)
}

type service struct {
	organizations     domain.OrganizationsRepository
	orgAdmins         domain.OrgsAdminsRepository
	departments       domain.DepartmentsRepository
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
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.orgAdmins = adapters.NewOrgsAdminsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*organizations.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	// Platform admins bypass the orgs_admins ownership check so they
	// can inspect appointments for any organization.
	if auth.GetCurrentUser(ctx).IsPlatformAdmin() {
		return org, nil
	}

	_, err = s.orgAdmins.GetOne(ctx, domain.GetOrgAdminInput{
		OrganizationID: input.OrganizationID,
		AdminID:        auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		if errors.Is(err, domain.ErrOrgAdminNotFound) {
			return nil, organizations.ErrOrgNotFound
		}
		return nil, err
	}

	return org, nil
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*departments.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, departments.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorDepartmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	doc, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if doc.DepartmentID != input.DepartmentID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if doc.OrganizationID != input.OrganizationID {
		return nil, docdepts.ErrDocDepNotFound
	}

	return doc, nil
}

type getAppointmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

func (s *service) getAppointment(ctx context.Context, input getAppointmentInput) (*domain.Appointment, error) {
	appt, err := s.appointments.GetOne(ctx, domain.GetAppointmentInput{AppointmentID: input.AppointmentID})
	if err != nil {
		return nil, err
	}

	if appt.OrganizationID != input.OrganizationID {
		return nil, domain.ErrApptNotFound
	}
	if appt.DepartmentID != input.DepartmentID {
		return nil, domain.ErrApptNotFound
	}
	if appt.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain.ErrApptNotFound
	}

	return appt, nil
}

type GetAppointmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	AppointmentID      string `json:"appointment_id"`
}

// swagger:response getAppointmentResponseForOrgAdmin
type getAppointmentResponseWrapper struct {
	// in: body
	Body GetAppointmentResponse
}

// swagger:model GetAppointmentResponseForOrgAdmin
type GetAppointmentResponse struct {
	Appointment *domain.Appointment `json:"appointment"`
	Patient     *users.User         `json:"patient"`
}

func (s *service) GetAppointment(ctx context.Context, input GetAppointmentInput) (*GetAppointmentResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	appt, err := s.getAppointment(ctx, getAppointmentInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
		AppointmentID:      input.AppointmentID,
	})
	if err != nil {
		return nil, err
	}

	user, err := s.users.GetOne(ctx, domain.GetUserInput{UserID: appt.PatientUserID})

	return &GetAppointmentResponse{Appointment: appt, Patient: user}, nil
}

// swagger:parameters getManyAppointmentsForOrgAdmin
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
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	DateFrom           string `json:"date_from"`
	DateTo             string `json:"date_to"`
}

// swagger:response getManyAppointmentsResponseForOrgAdmin
type getManyAppointmentsResponseWrapper struct {
	// in: body
	Body GetManyAppointmentsResponse
}

// swagger:model GetManyAppointmentsResponseForOrgAdmin
type GetManyAppointmentsResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetManyAppointments(ctx context.Context, input GetManyAppointmentsInput) (*GetManyAppointmentsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDepartment(ctx, getDepartmentInput{DepartmentID: input.DepartmentID, OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	_, err = s.getDoctorDepartment(ctx, getDoctorDepartmentInput{
		OrganizationID:     input.OrganizationID,
		DepartmentID:       input.DepartmentID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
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
