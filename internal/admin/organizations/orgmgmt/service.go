package orgmgmt

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/organizations"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
	GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error)
	DeleteOrganization(ctx context.Context, input DeleteOrganizationInput) error
}

type service struct {
	organizations domain.OrganizationsRepository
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
	orgs, err := s.organizations.GetMany(ctx, domain.GetManyOrganizationsInput{AdminID: auth.GetCurrentUser(ctx).ID})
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
