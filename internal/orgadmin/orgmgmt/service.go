package orgmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/orgmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/orgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error)
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
	GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error)
}

type service struct {
	pg            *pgxpool.Pool
	organizations domain.OrganizationsRepository
	orgsAdmins    domain.OrgsAdminsRepository
	userRoles     domain.UserRolesRepository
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
		d.userRoles = adapters.NewUserRolesRepositoryPg(pg)
	}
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

		userRole, err := s.userRoles.GetOne(ctx, tx, domain.GetUserRoleInput{
			UserID: auth.GetCurrentUser(ctx).ID,
			RoleID: 3,
		})
		if err != nil && !errors.Is(err, domain.ErrUserRoleNotFound) {
			return err
		}
		if userRole == nil {
			if err := s.userRoles.Create(ctx, tx, domain.CreateUserRoleInput{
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
	Organization *domain.Organization `json:"organization"`
}

func (s *service) GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	if org.AdminID != auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrOrgNotFound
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
	Organizations []*domain.Organization `json:"organizations"`
}

func (s *service) GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error) {
	orgs, err := s.organizations.GetMany(ctx, domain.GetManyOrganizationsInput{AdminID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		return nil, err
	}

	return &GetManyOrganizationsResponse{Organizations: orgs}, nil
}
