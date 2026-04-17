package orgadmins

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgadmins/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgadmins/domain"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/organizations"
)

type Service interface {
	GetManyOrgAdmins(ctx context.Context, input GetManyOrgAdminsInput) (*GetManyOrgAdminsResponse, error)
}

type service struct {
	organizations domain.OrganizationsRepository
	orgAdmins     domain.OrgAdminsRepository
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

type GetManyOrgAdminsInput struct {
	OrganizationID string `json:"organization_id"`
}

// swagger:response getManyOrgAdminsResponseForAdmin
type getManyOrgAdminsResponseWrapper struct {
	// in: body
	Body GetManyOrgAdminsResponse
}

// swagger:model GetManyOrgAdminsResponseForAdmin
type GetManyOrgAdminsResponse struct {
	Admins []*domain.OrgAdmin `json:"admins"`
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
