package organizations

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/organizations/domain"
)

type Service interface {
	GetManyOrganizations(ctx context.Context, input GetManyOrganizationsInput) (*GetManyOrganizationsResponse, error)
	GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error)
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

/*
func WithPostgres(pg *pgxpool.Pool) option {
	return func(d *service) {
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}
*/

type GetManyOrganizationsInput struct{}

type GetManyOrganizationsResponse struct {
	Organizations []*domain.Organization `json:"organizations"`
}

func (s *service) GetManyOrganizations(ctx context.Context, input GetManyOrganizationsInput) (*GetManyOrganizationsResponse, error) {
	orgs, err := s.organizations.GetMany(ctx, domain.GetManyOrganizationsInput{})
	if err != nil {
		return nil, err
	}

	return &GetManyOrganizationsResponse{Organizations: orgs}, nil
}

type GetOrganizationInput struct {
	ID string `json:"id"`
}

type GetOrganizationResponse struct {
	Organization *domain.Organization `json:"organization"`
}

func (s *service) GetOrganization(ctx context.Context, input GetOrganizationInput) (*GetOrganizationResponse, error) {
	org, err := s.organizations.GetOne(ctx, domain.GetOrganizationInput{})
	if err != nil {
		return nil, err
	}

	return &GetOrganizationResponse{Organization: org}, nil
}
