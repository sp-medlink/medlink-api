package orgmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	adapters2 "github.com/sp-medlink/medlink-api/internal/orgadmin/orgmgmt/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/orgadmin/orgmgmt/domain"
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
	organizations domain2.OrganizationsRepository
	orgsAdmins    domain2.OrgsAdminsRepository
	usersRoles    domain2.UsersRolesRepository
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
		d.usersRoles = adapters2.NewUsersRolesRepositoryPg(pg)
	}
}

type CreateOrganizationInput struct {
	Name         string `json:"name"`
	UIN          string `json:"uin"`
	Address      string `json:"address"`
	PhoneNumber  string `json:"phone_number"`
	LaunchDate   string `json:"launch_date"`
	WorkingHours string `json:"working_hours"`
}

type CreateOrganizationResponse struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error) {
	var orgId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		orgId, err := s.organizations.Create(ctx, tx, domain2.CreateOrganizationInput{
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

		if err := s.orgsAdmins.Create(ctx, tx, domain2.CreateOrgAdminInput{
			OrganizationID: orgId,
			AdminID:        auth.GetCurrentUser(ctx).ID,
		}); err != nil {
			return err
		}

		userRole, err := s.usersRoles.GetOne(ctx, tx, domain2.GetUserRoleInput{
			UserID: auth.GetCurrentUser(ctx).ID,
			RoleID: 3,
		})
		if err != nil && !errors.Is(err, domain2.ErrUserRoleNotFound) {
			return err
		}
		if userRole == nil {
			if err := s.usersRoles.Create(ctx, tx, domain2.CreateUserRoleInput{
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

type GetOrganizationResponse struct {
	Organization *domain2.Organization `json:"organization"`
}

func (s *service) GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error) {
	org, err := s.organizations.GetOne(ctx, domain2.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return &GetOrganizationResponse{Organization: org}, nil
}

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
