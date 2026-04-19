package myorgsched

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgsched/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/doctors/myorgsched/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/departments"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error)
}

type service struct {
	organizations     domain.OrganizationsRepository
	orgAdmins         domain.OrgsAdminsRepository
	departments       domain.DepartmentsRepository
	schedule          domain.ScheduleRepository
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
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.orgAdmins = adapters.NewOrgsAdminsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.schedule = adapters.NewScheduleRepositoryPg(pg)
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

	// Platform admins bypass the orgs_admins ownership check so they
	// can inspect schedules for any organization.
	if auth.GetCurrentUser(ctx).IsPlatformAdmin() {
		return org, nil
	}

	_, err = s.orgAdmins.GetOne(ctx, domain.GetOrgAdminInput{
		OrganizationID: input.OrganizationID,
		AdminID:        auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		if errors.Is(err, orgadmins.ErrOrgAdminNotFound) {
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

type GetManyScheduleInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyScheduleResponseForOrgAdmin
type getManyScheduleResponseWrapper struct {
	// in: body
	Body GetManyScheduleResponse
}

// swagger:model GetManyScheduleResponseForOrgAdmin
type GetManyScheduleResponse struct {
	DoctorsSchedule []*domain.Schedule `json:"schedule"`
}

func (s *service) GetManySchedule(ctx context.Context, input GetManyScheduleInput) (*GetManyScheduleResponse, error) {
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

	schedule, err := s.schedule.GetMany(ctx, domain.GetManyScheduleInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		OrderBy:            "ds.weekday ASC, ds.start_time ASC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyScheduleResponse{DoctorsSchedule: schedule}, nil
}
