package docappts

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5/pgxpool"
	adapters2 "github.com/sp-medlink/medlink-api/internal/user/doctors/docappts/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/user/doctors/docappts/domain"
)

type Service interface {
	GetDoctorAppointmentsFromToday(ctx context.Context, input GetDoctorAppointmentsFromTodayInput) (*GetDoctorAppointmentsFromTodayResponse, error)
}

type service struct {
	appointments      domain2.AppointmentsRepository
	organizations     domain2.OrganizationsRepository
	departments       domain2.DepartmentsRepository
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
		d.organizations = adapters2.NewOrganizationsRepositoryPg(pg)
		d.departments = adapters2.NewDepartmentsRepositoryPg(pg)
		d.doctorDepartments = adapters2.NewDoctorDepartmentsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*domain2.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain2.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	if !org.IsActive {
		return nil, domain2.ErrOrgNotFound
	}

	return org, nil
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*domain2.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain2.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, domain2.ErrDepNotFound
	}

	if !dep.IsActive {
		return nil, domain2.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorDepartmentInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*domain2.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain2.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DepartmentID != input.DepartmentID {
		return nil, domain2.ErrDocDepNotFound
	}
	if docDep.OrganizationID != input.OrganizationID {
		return nil, domain2.ErrDocDepNotFound
	}
	if !docDep.IsActive {
		return nil, domain2.ErrDocDepNotFound
	}

	return docDep, nil
}

type GetDoctorAppointmentsFromTodayInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getDoctorAppointmentsFromTodayResponse
type getDoctorAppointmentsFromTodayResponseWrapper struct {
	// in: body
	Body GetDoctorAppointmentsFromTodayResponse
}

// swagger:model
type GetDoctorAppointmentsFromTodayResponse struct {
	Appointments []*domain2.Appointment `json:"appointments"`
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

	// TODO: order appointments by date ASC and time ASC
	appts, err := s.appointments.GetMany(ctx, domain2.GetManyAppointmentsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		Date:               time.Now(),
	})
	if err != nil {
		return nil, err
	}

	return &GetDoctorAppointmentsFromTodayResponse{Appointments: appts}, nil
}
