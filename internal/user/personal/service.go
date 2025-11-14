package personal

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/personal/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/personal/domain"
)

type Service interface {
	GetPersonalProfile(ctx context.Context) (*GetPersonalProfileResponse, error)
}

type service struct {
	users domain.UsersRepository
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
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}

// swagger-ui:response getPersonalProfileResponse
type getPersonalProfileResponseWrapper struct {
	// in: body
	Body GetPersonalProfileResponse
}

// swagger-ui:model
type GetPersonalProfileResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) GetPersonalProfile(ctx context.Context) (*GetPersonalProfileResponse, error) {
	user, err := s.users.GetOne(ctx, domain.GetUserInput{
		ID: auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		return nil, err
	}

	return &GetPersonalProfileResponse{
		User: user,
	}, nil
}
