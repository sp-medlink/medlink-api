package orgmgmt

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/organizations"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error)
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
	GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error)
	DeleteOrganization(ctx context.Context, input DeleteOrganizationInput) error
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

type getOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

func (s *service) getOrganization(ctx context.Context, input getOrganizationInput) (*organizations.Organization, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	return org, nil
}

// swagger:parameters createOrganizationForAdmin
type createOrganizationParamsWrapper struct {
	// in: body
	// required: true
	Body CreateOrganizationInput
}

// swagger:model CreateOrganizationInputForAdmin
//
// Platform-admin create-organization input.
//
// `initial_admin_user_id` is the `users.id` of the person who will own
// this org as its first org-admin. They will be auto-elevated to the
// `admin` base role (idempotent) and inserted into `orgs_admins` in the
// same transaction as the organization row. Medlink operators
// (platform admins) do NOT themselves become admins of the orgs they
// create — that would blur the product boundary between operator and
// tenant.
type CreateOrganizationInput struct {
	AvatarPath         string `json:"avatar_path"`
	Name               string `json:"name"`
	UIN                string `json:"uin"`
	Address            string `json:"address"`
	PhoneNumber        string `json:"phone_number"`
	LaunchDate         string `json:"launch_date"`
	WorkingHours       string `json:"working_hours"`
	InitialAdminUserID string `json:"initial_admin_user_id"`
}

// swagger:response createOrganizationResponseForAdmin
type createOrganizationResponseWrapper struct {
	// in: body
	Body CreateOrganizationResponse
}

// swagger:model CreateOrganizationResponseForAdmin
type CreateOrganizationResponse struct {
	OrganizationID string `json:"organization_id"`
}

// CreateOrganization provisions a new tenant and bootstraps its first
// admin in a single transaction:
//  1. Ensure `initial_admin_user_id` has the `admin` base role (no-op
//     if they already do — auto-elevate semantics).
//  2. Insert the organization row.
//  3. Insert the orgs_admins(org_id, admin_id=initial_admin_user_id) row.
//
// If the target user does not exist, step 1's FK violation rolls the
// whole thing back and we surface domain.ErrInitialAdminNotFound.
// Unique-violation on the UIN returns domain.ErrOrgExists.
func (s *service) CreateOrganization(ctx context.Context, input CreateOrganizationInput) (*CreateOrganizationResponse, error) {
	var orgID string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.userRoles.EnsureAdminRole(ctx, tx, input.InitialAdminUserID); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				return domain.ErrInitialAdminNotFound
			}
			return err
		}

		createdOrgID, err := s.organizations.Create(ctx, tx, domain.CreateOrganizationInput{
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
			if errors.As(err, &pgErr) && pgErr.Code == "23505" {
				return domain.ErrOrgExists
			}
			return err
		}

		orgID = createdOrgID

		if err := s.orgsAdmins.Create(ctx, tx, domain.CreateOrgAdminInput{
			OrganizationID: createdOrgID,
			AdminID:        input.InitialAdminUserID,
		}); err != nil {
			var pgErr *pgconn.PgError
			if errors.As(err, &pgErr) && pgErr.Code == "23503" {
				// Belt-and-braces: can only trip if step 1 was a no-op
				// because the role already existed, yet the user row
				// vanished between calls — effectively impossible inside
				// a tx, but we map it the same way for safety.
				return domain.ErrInitialAdminNotFound
			}
			return err
		}

		return nil
	}); err != nil {
		return nil, err
	}

	return &CreateOrganizationResponse{OrganizationID: orgID}, nil
}

type GetOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getOrganizationResponseForAdmin
type getOrganizationResponseWrapper struct {
	// in: body
	Body GetOrganizationResponse
}

// swagger:model GetOrganizationResponseForAdmin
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

// swagger:response getManyOrganizationsResponseForAdmin
type getManyOrganizationsResponseWrapper struct {
	// in: body
	Body GetManyOrganizationsResponse
}

// swagger:model GetManyOrganizationsResponseForAdmin
type GetManyOrganizationsResponse struct {
	Organizations []*organizations.Organization `json:"organizations"`
}

func (s *service) GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error) {
	orgs, err := s.organizations.GetMany(ctx, domain.GetManyOrganizationsInput{})
	if err != nil {
		return nil, err
	}

	return &GetManyOrganizationsResponse{Organizations: orgs}, nil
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
