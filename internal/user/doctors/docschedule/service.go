package docschedule

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/doctors/docschedule/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

type Service interface {
	GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error)
}

type service struct {
	doctorsSchedule   domain.DoctorsScheduleRepository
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
		d.doctorsSchedule = adapters.NewDoctorsScheduleRepositoryPg(pg)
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

type GetManyDoctorsScheduleInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyDoctorsScheduleResponse
type getManyDoctorsScheduleResponseWrapper struct {
	// in: body
	Body GetManyDoctorsScheduleResponse
}

// swagger:model
type GetManyDoctorsScheduleResponse struct {
	Schedule []*domain.DoctorSchedule `json:"schedule"`
}

func (s *service) GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error) {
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

	schedule, err := s.doctorsSchedule.GetMany(ctx, domain.GetManyDoctorsScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		IsActive:           true,
		OrderBy:            "ds.weekday ASC, ds.start_time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsScheduleResponse{Schedule: schedule}, nil
}
