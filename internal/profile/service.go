package profile

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/profile/adapters"
	"github.com/sp-medlink/medlink-api/internal/profile/domain"
)

type Service interface {
	GetPersonalProfile(ctx context.Context, input GetPersonalProfileInput) (*GetPersonalProfileResponse, error)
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

type GetPersonalProfileInput struct {
	UserID string `json:"user_id"`
}

type GetPersonalProfileResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) GetPersonalProfile(ctx context.Context, input GetPersonalProfileInput) (*GetPersonalProfileResponse, error) {
	user, err := s.users.GetOne(ctx, domain.GetUserInput{
		ID: input.UserID,
	})
	if err != nil {
		return nil, err
	}

	return &GetPersonalProfileResponse{
		User: user,
	}, nil
}
