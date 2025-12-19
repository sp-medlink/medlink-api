package myprofile

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile/domain"
)

type Service interface {
	GetProfile(ctx context.Context) (*GetProfileResponse, error)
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

// swagger:response getProfileResponseForUser
type getProfileResponseWrapper struct {
	// in: body
	Body GetProfileResponse
}

// swagger:model GetProfileResponseForUser
type GetProfileResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) GetProfile(ctx context.Context) (*GetProfileResponse, error) {
	user, err := s.users.GetOne(ctx, domain.GetUserInput{
		UserID: auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		return nil, err
	}

	return &GetProfileResponse{
		User: user,
	}, nil
}
