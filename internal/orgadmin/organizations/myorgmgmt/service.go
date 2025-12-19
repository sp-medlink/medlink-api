package myorgmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	adapters2 "github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error)
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
	GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error)
	UpdateOrganization(ctx context.Context, input UpdateOrganizationInput) error
	DeleteOrganization(ctx context.Context, input DeleteOrganizationInput) error
	SetOrganizationStatus(ctx context.Context, input SetOrganizationStatusInput) error
}

type service struct {
	pg            *pgxpool.Pool
	organizations domain2.OrganizationsRepository
	orgsAdmins    domain2.OrgsAdminsRepository
	userRoles     domain2.UserRolesRepository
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
		d.organizations = adapters2.NewOrganizationsRepositoryPg(pg)
		d.orgsAdmins = adapters2.NewOrgsAdminsRepositoryPg(pg)
		d.userRoles = adapters2.NewUserRolesRepositoryPg(pg)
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

	for _, id := range org.AdminsID {
		if id == auth.GetCurrentUser(ctx).ID {
			return org, nil
		}
	}

	return nil, domain2.ErrOrgNotFound
}

// swagger:parameters createOrganization
type createOrganizationParams struct {
	// in: body
	// required: true
	Body CreateOrganizationInput
}

// swagger:model
type CreateOrganizationInput struct {
	AvatarPath   string `json:"avatar_path"`
	Name         string `json:"name"`
	UIN          string `json:"uin"`
	Address      string `json:"address"`
	PhoneNumber  string `json:"phone_number"`
	LaunchDate   string `json:"launch_date"`
	WorkingHours string `json:"working_hours"`
}

// swagger:response createOrganizationResponse
type createOrganizationResponseWrapper struct {
	// in: body
	Body CreateOrganizationResponse
}

// swagger:model
type CreateOrganizationResponse struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error) {
	var orgId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		organizationId, err := s.organizations.Create(ctx, tx, domain2.CreateOrganizationInput{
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
					return domain2.ErrOrgExists
				}
			}

			return err
		}

		orgId = organizationId

		if err := s.orgsAdmins.Create(ctx, tx, domain2.CreateOrgAdminInput{
			OrganizationID: organizationId,
			AdminID:        auth.GetCurrentUser(ctx).ID,
		}); err != nil {
			return err
		}

		userRole, err := s.userRoles.GetOne(ctx, tx, domain2.GetUserRoleInput{
			UserID: auth.GetCurrentUser(ctx).ID,
			RoleID: 3,
		})
		if err != nil && !errors.Is(err, domain2.ErrUserRoleNotFound) {
			return err
		}
		if userRole == nil {
			if err := s.userRoles.Create(ctx, tx, domain2.CreateUserRoleInput{
				UserID: auth.GetCurrentUser(ctx).ID,
				RoleID: 3,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &CreateOrganizationResponse{OrganizationID: orgId}, nil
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
	Organization *domain2.Organization `json:"organization"`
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

// swagger:model GetManyOrganizationsResponseResponseForOrgAdmin
type GetManyOrganizationsResponse struct {
	Organizations []*domain2.Organization `json:"organizations"`
}

func (s *service) GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error) {
	orgs, err := s.organizations.GetMany(ctx, domain2.GetManyOrganizationsInput{AdminID: auth.GetCurrentUser(ctx).ID})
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

	return s.organizations.Update(ctx, domain2.UpdateOrganizationInput{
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

	return s.organizations.Delete(ctx, domain2.DeleteOrganizationInput{OrganizationID: input.OrganizationID})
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

type SetOrganizationStatusInput struct {
	OrganizationID string `json:"organization_id"`
	IsActive       bool   `json:"is_active"`
}

func (s *service) SetOrganizationStatus(ctx context.Context, input SetOrganizationStatusInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	return s.organizations.UpdateStatus(ctx, domain2.SetOrganizationStatusInput{
		OrganizationID: input.OrganizationID,
		IsActive:       input.IsActive,
	})
}
