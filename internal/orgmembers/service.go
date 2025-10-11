package orgmembers

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/orgmembers/domain"
)

type Service interface {
	GetManyOrganizationMembers(ctx context.Context, input GetManyOrganizationMembersInput) (*GetManyOrganizationMembersResponse, error)
}

type service struct {
	userOrganizations domain.UserOrganizationsRepository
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

type GetManyOrganizationMembersInput struct {
	OrganizationID string `json:"organization_id"`
}

type GetManyOrganizationMembersResponse struct {
	Members []*domain.UserOrganization `json:"members"`
}

func (s *service) GetManyOrganizationMembers(ctx context.Context, input GetManyOrganizationMembersInput) (*GetManyOrganizationMembersResponse, error) {
	members, err := s.userOrganizations.GetMany(ctx, domain.GetManyUserOrganizationsInput{})
	if err != nil {
		return nil, err
	}

	return &GetManyOrganizationMembersResponse{Members: members}, nil
}
