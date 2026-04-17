package docappts

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docappts/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docappts/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

type Service interface {
	GetDoctorAppointmentsFromToday(ctx context.Context, input GetDoctorAppointmentsFromTodayInput) (*GetDoctorAppointmentsFromTodayResponse, error)
}

type service struct {
	appointments      domain.AppointmentsRepository
	organizations     domain.OrganizationsRepository
	departments       domain.DepartmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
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
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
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

	if !org.IsActive {
		return nil, organizations.ErrOrgNotFound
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

	if !dep.IsActive {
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
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DepartmentID != input.DepartmentID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if docDep.OrganizationID != input.OrganizationID {
		return nil, docdepts.ErrDocDepNotFound
	}
	if !docDep.IsActive {
		return nil, docdepts.ErrDocDepNotFound
	}

	return docDep, nil
}

// swagger:parameters getDoctorAppointmentsFromToday
type getDoctorAppointmentsFromTodayQueryParams struct {
	// Start date (YYYY-MM-DD)
	//
	// in: query
	DateFrom string `json:"date_from"`

	// End date (YYYY-MM-DD)
	//
	// in: query
	DateTo string `json:"date_to"`
}

type GetDoctorAppointmentsFromTodayInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
	DateFrom           string `json:"date_from"`
	DateTo             string `json:"date_to"`
}

// swagger:response getDoctorAppointmentsFromTodayResponse
type getDoctorAppointmentsFromTodayResponseWrapper struct {
	// in: body
	Body GetDoctorAppointmentsFromTodayResponse
}

// swagger:model
type GetDoctorAppointmentsFromTodayResponse struct {
	Appointments []*domain.Appointment `json:"appointments"`
}

func (s *service) GetDoctorAppointmentsFromToday(ctx context.Context, input GetDoctorAppointmentsFromTodayInput) (*GetDoctorAppointmentsFromTodayResponse, error) {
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

	dateFrom, _ := time.Parse("2006-01-02", input.DateFrom)
	if input.DateFrom == "" || dateFrom.Before(time.Now()) {
		dateFrom = time.Now()
	}

	appts, err := s.appointments.GetMany(ctx, domain.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		DateFrom:           dateFrom.Format("2006-01-02"),
		DateTo:             input.DateTo,
		OrderBy:            "a.date ASC, a.time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorAppointmentsFromTodayResponse{Appointments: appts}, nil
}
