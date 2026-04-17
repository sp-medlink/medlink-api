package organizations

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/organizations/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/organizations/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/organizations"
)

type Service interface {
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
	GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error)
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

type GetOrganizationInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getOrganizationResponseForUser
type getOrganizationResponseWrapper struct {
	// in: body
	Body GetOrganizationResponse
}

// swagger:model GetOrganizationResponseForUser
type GetOrganizationResponse struct {
	Organization *organizations.Organization `json:"organization"`
}

func (s *service) GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{OrganizationID: input.OrganizationID})
	if err != nil {
		return nil, err
	}

	if !org.IsActive {
		return nil, organizations.ErrOrgNotFound
	}

	return &GetOrganizationResponse{Organization: org}, nil
}

// swagger:response getManyOrganizationsResponseForUser
type getManyOrganizationsResponseWrapper struct {
	// in: body
	Body GetManyOrganizationsResponse
}

// swagger:model GetManyOrganizationsResponseForUser
type GetManyOrganizationsResponse struct {
	Organizations []*organizations.Organization `json:"organizations"`
}

func (s *service) GetManyOrganizations(ctx context.Context) (*GetManyOrganizationsResponse, error) {
	orgs, err := s.organizations.GetMany(ctx, domain.GetManyOrganizationsInput{
		IsActive: true,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyOrganizationsResponse{Organizations: orgs}, nil
}
