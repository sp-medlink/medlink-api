package myorgadmins

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins/adapters"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/orgadmins"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	CreateOrgAdmin(ctx context.Context, input CreateOrgAdminInput) error
	GetManyOrgAdmins(ctx context.Context, input GetManyOrgAdminsInput) (*GetManyOrgAdminsResponse, error)
	DeleteOrgAdmin(ctx context.Context, input DeleteOrgAdminInput) error
}

type service struct {
	organizations domain.OrganizationsRepository
	orgAdmins     domain.OrgAdminsRepository
	users         domain.UsersRepository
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
		d.orgAdmins = adapters.NewOrgAdminsRepositoryPg(pg)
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
	// can manage admins of any organization.
	if auth.GetCurrentUser(ctx).IsPlatformAdmin() {
		return org, nil
	}

	_, err = s.orgAdmins.GetOne(ctx, domain.GetOrgAdminInput{OrganizationID: input.OrganizationID, AdminID: auth.GetCurrentUser(ctx).ID})
	if err != nil {
		if errors.Is(err, orgadmins.ErrOrgAdminNotFound) {
			return nil, organizations.ErrOrgNotFound
		}
		return nil, err
	}

	return org, nil
}

// swagger:parameters createOrgAdmin
type createOrgAdminParamsWrapper struct {
	// in: body
	// required: true
	Body CreateOrgAdminParams
}

// swagger:model
type CreateOrgAdminParams struct {
	UserID string `json:"user_id"`
}

type CreateOrgAdminInput struct {
	OrganizationID string `json:"organization_id"`
	UserID         string `json:"user_id"`
}

func (s *service) CreateOrgAdmin(ctx context.Context, input CreateOrgAdminInput) error {
	org, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	if !org.IsActive {
		return domain.ErrOrgInactive
	}

	_, err = s.users.GetOne(ctx, domain.GetUserInput{UserID: input.UserID})
	if err != nil {
		return err
	}

	if err := s.orgAdmins.Create(ctx, domain.CreateOrgAdminInput{
		OrganizationID: input.OrganizationID,
		UserID:         input.UserID,
	}); err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return domain.ErrOrgAdminExists
			}
		}

		return err
	}

	return nil
}

type GetManyOrgAdminsInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getManyOrgAdminsResponseForOrgAdmin
type getManyOrgAdminsResponseWrapper struct {
	// in: body
	Body GetManyOrgAdminsResponse
}

// swagger:model GetManyOrgAdminsResponseForOrgAdmin
type GetManyOrgAdminsResponse struct {
	Admins []*orgadmins.OrgAdmin `json:"admins"`
}

func (s *service) GetManyOrgAdmins(ctx context.Context, input GetManyOrgAdminsInput) (*GetManyOrgAdminsResponse, error) {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	admins, err := s.orgAdmins.GetMany(ctx, domain.GetManyOrgAdminsInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return &GetManyOrgAdminsResponse{Admins: admins}, nil
}

type DeleteOrgAdminInput struct {
	OrganizationID string `json:"organization_id"`
	UserID         string `json:"user_id"`
}

func (s *service) DeleteOrgAdmin(ctx context.Context, input DeleteOrgAdminInput) error {
	_, err := s.getOrganization(ctx, getOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return err
	}

	_, err = s.orgAdmins.GetOne(ctx, domain.GetOrgAdminInput{
		OrganizationID: input.OrganizationID,
		AdminID:        input.UserID,
	})
	if err != nil {
		return err
	}

	return s.orgAdmins.Delete(ctx, domain.DeleteOrgAdminInput{
		OrganizationID: input.OrganizationID,
		AdminID:        input.UserID,
	})
}
