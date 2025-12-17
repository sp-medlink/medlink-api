package docschedule

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/docschedule/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/docschedule/domain"
)

type Service interface {
	GetManyDoctorsSchedule(ctx context.Context, input GetManyDoctorsScheduleInput) (*GetManyDoctorsScheduleResponse, error)
}

type service struct {
	doctorsSchedule domain.DoctorsScheduleRepository
	organizations   domain.OrganizationsRepository
	departments     domain.DepartmentsRepository
	doctors         domain.DoctorsRepository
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
		d.doctors = adapters.NewDoctorsRepositoryPg(pg)
	}
}

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*domain.Organization, error) {
	return s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
}

type getDepartmentInput struct {
	DepartmentID   string `json:"department_id"`
	OrganizationID string `json:"organization_id"`
}

func (s *service) getDepartment(ctx context.Context, input getDepartmentInput) (*domain.Department, error) {
	dep, err := s.departments.GetOne(ctx, domain.GetDepartmentInput{DepartmentID: input.DepartmentID})
	if err != nil {
		return nil, err
	}

	if dep.OrganizationID != input.OrganizationID {
		return nil, domain.ErrDepNotFound
	}

	return dep, nil
}

type getDoctorInput struct {
	OrganizationID     string `json:"organization_id"`
	DepartmentID       string `json:"department_id"`
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctor(ctx context.Context, input getDoctorInput) (*domain.Doctor, error) {
	doc, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if doc.DepartmentID != input.DepartmentID {
		return nil, domain.ErrDepNotFound
	}
	if doc.OrganizationID != input.OrganizationID {
		return nil, domain.ErrDepNotFound
	}

	return doc, nil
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

	_, err = s.getDoctor(ctx, getDoctorInput{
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
	})
	if err != nil {
		return nil, err
	}

	return &GetManyDoctorsScheduleResponse{Schedule: schedule}, nil
}
