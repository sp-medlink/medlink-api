package myorgmgmt

import (
	"context"
	"errors"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgrequests"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orstatuses"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error)
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
	GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error)
	UpdateOrganization(ctx context.Context, input UpdateOrganizationInput) error
	DeleteOrganization(ctx context.Context, input DeleteOrganizationInput) error
	SetOrganizationActiveStatus(ctx context.Context, input SetOrganizationActiveStatusInput) error
	GetOrgRequest(ctx context.Context, input GetOrgRequestInput) (*GetOrgRequestResponse, error)
	GetManyOrgRequests(ctx context.Context) (*GetManyOrgRequestsResponse, error)
}

type service struct {
	pg                *pgxpool.Pool
	organizations     domain.OrganizationsRepository
	orgsAdmins        domain.OrgsAdminsRepository
	departments       domain.DepartmentsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
	doctorSchedule    domain.ScheduleRepository
	appointments      domain.AppointmentsRepository
	orgRequests       domain.OrgRequestsRepository
	orStatuses        domain.ORStatusesRepository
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
		d.pg = pg
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
		d.orgsAdmins = adapters.NewOrgsAdminsRepositoryPg(pg)
		d.departments = adapters.NewDepartmentsRepositoryPg(pg)
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
		d.doctorSchedule = adapters.NewScheduleRepositoryPg(pg)
		d.appointments = adapters.NewAppointmentsRepositoryPg(pg)
		d.orgRequests = adapters.NewOrgRequestsRepositoryPg(pg)
		d.orStatuses = adapters.NewORStatusesRepositoryPg(pg)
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

	_, err = s.orgsAdmins.GetOne(ctx, domain.GetOrgAdminInput{OrganizationID: input.OrganizationID, AdminID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		if errors.Is(err, orgadmins.ErrOrgAdminNotFound) {
			return nil, organizations.ErrOrgNotFound
		}
		return nil, err
	}

	return org, nil
}

// swagger:parameters createOrgRequestForOrgAdmin
type createOrganizationParams struct {
	// in: body
	// required: true
	Body CreateOrganizationInput
}

// swagger:model CreateOrgRequestForOrgAdminInput
type CreateOrganizationInput struct {
	AvatarPath   string `json:"avatar_path"`
	Name         string `json:"name"`
	UIN          string `json:"uin"`
	Address      string `json:"address"`
	PhoneNumber  string `json:"phone_number"`
	LaunchDate   string `json:"launch_date"`
	WorkingHours string `json:"working_hours"`
}

// swagger:response createOrganizationResponseForOrgAdmin
type createOrganizationResponseWrapper struct {
	// in: body
	Body CreateOrganizationResponse
}

// swagger:model CreateOrganizationResponseForOrgAdmin
type CreateOrganizationResponse struct {
	RequestID string `json:"request_id"`
}

func (s *service) CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error) {
	reqId, err := s.orgRequests.Create(ctx, nil, domain.CreateOrgRequestInput{
		UserID:       auth.GetCurrentUser(ctx).ID,
		AvatarPath:   input.AvatarPath,
		Name:         input.Name,
		UIN:          input.UIN,
		Address:      input.Address,
		PhoneNumber:  input.PhoneNumber,
		LaunchDate:   input.LaunchDate,
		WorkingHours: input.WorkingHours,
	})
	if err != nil {
		return nil, err
	}

	/*
		var orgId string

		if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
			organizationId, err := s.organizations.Create(ctx, tx, domain.CreateOrganizationInput{
				AvatarPath:   input.AvatarPath,
				Name:         input.Name,
				UIN:          input.UIN,
				Address:      input.Address,
				PhoneNumber:  input.PhoneNumber,
				LaunchDate:   input.LaunchDate,
				WorkingHours: input.WorkingHours,
			})
			if err != nil {
				var pgErr *pgconn.PgError
				if errors.As(err, &pgErr) {
					if pgErr.Code == "23505" {
						return domain.ErrOrgExists
					}
				}

				return err
			}

			orgId = organizationId

			if err := s.orgsAdmins.Create(ctx, tx, domain.CreateOrgAdminInput{
				OrganizationID: organizationId,
				AdminID:        auth.GetCurrentUser(ctx).ID,
			}); err != nil {
				return err
			}

			return nil
		}); err != nil {
			return nil, err
		}
	*/

	return &CreateOrganizationResponse{RequestID: reqId}, nil
}

type GetOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getOrganizationResponse
type getOrganizationResponseWrapper struct {
	// in: body
	Body GetOrganizationResponse
}

// swagger:model GetOrganizationResponseForOrgAdmin
type GetOrganizationResponse struct {
	Organization *organizations.Organization `json:"organization"`
}

func (s *service) GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error) {
	org, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return &GetOrganizationResponse{Organization: org}, nil
}

// swagger:response getManyOrganizationsResponse
type getManyOrganizationsResponseWrapper struct {
	// in: body
	Body GetManyOrganizationsResponse
}

// swagger:model GetManyOrganizationsResponseForOrgAdmin
type GetManyOrganizationsResponse struct {
	Organizations []*organizations.Organization `json:"organizations"`
}

func (s *service) GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error) {
	orgs, err := s.organizations.GetMany(ctx, domain.GetManyOrganizationsInput{AdminID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetManyOrganizationsResponse{Organizations: orgs}, nil
}

// swagger:parameters updateOrganization
type updateOrganizationParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateOrganizationParams
}

// swagger:model
type UpdateOrganizationParams struct {
	AvatarPath   string `json:"avatar_path"`
	Name         string `json:"name"`
	UIN          string `json:"uin"`
	Address      string `json:"address"`
	PhoneNumber  string `json:"phone_number"`
	LaunchDate   string `json:"launch_date"`
	WorkingHours string `json:"working_hours"`
}

type UpdateOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
	AvatarPath     string `json:"avatar_path"`
	Name           string `json:"name"`
	UIN            string `json:"uin"`
	Address        string `json:"address"`
	PhoneNumber    string `json:"phone_number"`
	LaunchDate     string `json:"launch_date"`
	WorkingHours   string `json:"working_hours"`
}

func (s *service) UpdateOrganization(ctx context.Context, input UpdateOrganizationInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	return s.organizations.Update(ctx, domain.UpdateOrganizationInput{
		OrganizationID: input.OrganizationID,
		AvatarPath:     input.AvatarPath,
		Name:           input.Name,
		UIN:            input.UIN,
		Address:        input.Address,
		PhoneNumber:    input.PhoneNumber,
		LaunchDate:     input.LaunchDate,
		WorkingHours:   input.WorkingHours,
	})
}

type DeleteOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) DeleteOrganization(ctx context.Context, input DeleteOrganizationInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	return s.organizations.Delete(ctx, domain.DeleteOrganizationInput{OrganizationID: input.OrganizationID})
}

// swagger:parameters setOrganizationStatus
type setOrganizationStatusParamsWrapper struct {
	// in: body
	// required: true
	Body SetOrganizationStatusParams
}

// swagger:model
type SetOrganizationStatusParams struct {
	IsActive bool `json:"is_active"`
}

type SetOrganizationActiveStatusInput struct {
	OrganizationID string `json:"organization_id"`
	IsActive       bool   `json:"is_active"`
}

func (s *service) SetOrganizationActiveStatus(ctx context.Context, input SetOrganizationActiveStatusInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.organizations.SetActiveStatus(ctx, tx, domain.SetOrganizationActiveStatusInput{
			OrganizationID: input.OrganizationID,
			IsActive:       input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.departments.SetEnabledStatus(ctx, tx, domain.SetDepartmentEnabledStatusInput{
			OrganizationID: input.OrganizationID,
			IsEnabled:      input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorDepartments.SetEnabledStatus(ctx, tx, domain.SetDoctorDepartmentEnabledStatusInput{
			OrganizationID: input.OrganizationID,
			IsEnabled:      input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.doctorSchedule.SetEnabledStatus(ctx, tx, domain.SetScheduleEnabledStatusInput{
			OrganizationID: input.OrganizationID,
			IsEnabled:      input.IsActive,
		}); err != nil {
			return err
		}

		if err := s.appointments.SetEnabledStatus(ctx, tx, domain.SetAppointmentEnabledStatusInput{
			OrganizationID:  input.OrganizationID,
			IsEnabled:       input.IsActive,
			FromDateAndTime: time.Now(),
		}); err != nil {
			return err
		}

		return nil
	}); err != nil {
		return err
	}

	return nil
}

type GetOrgRequestInput struct {
	RequestID string `json:"request_id"`
}

// swagger:response getDDRequestResponseForDoctor
type getDDRequestResponseWrapper struct {
	// in: body
	Body GetOrgRequestResponse
}

// swagger:model GetDDRequestResponseForDoctor
type GetOrgRequestResponse struct {
	Request *orgrequests.OrgRequest `json:"request"`
	Status  *orstatuses.ORStatus    `json:"status"`
}

func (s *service) GetOrgRequest(ctx context.Context, input GetOrgRequestInput) (*GetOrgRequestResponse, error) {
	req, err := s.orgRequests.GetOne(ctx, domain.GetOrgRequestInput{RequestID: input.RequestID})
	if err != nil {
		return nil, err
	}

	status, err := s.orStatuses.GetOne(ctx, domain.GetORStatusInput{RequestID: input.RequestID})
	if err != nil && !errors.Is(err, orstatuses.ErrORStatusNotFound) {
		return nil, err
	}

	return &GetOrgRequestResponse{Request: req, Status: status}, nil
}

// swagger:response getManyDDRequestsResponseForDoctor
type getManyDDRequestsResponseWrapper struct {
	// in: body
	Body GetManyOrgRequestsResponse
}

// swagger:model GetManyDDRequestsResponseForDoctor
type GetManyOrgRequestsResponse struct {
	Requests []*orgrequests.OrgRequest `json:"requests"`
}

func (s *service) GetManyOrgRequests(ctx context.Context) (*GetManyOrgRequestsResponse, error) {
	reqs, err := s.orgRequests.GetMany(ctx, domain.GetManyOrgRequestsInput{UserID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetManyOrgRequestsResponse{Requests: reqs}, nil
}
