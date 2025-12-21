package users

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/doctor/users/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/users/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	GetUser(ctx context.Context, input GetUserInput) (*GetUserResponse, error)
	GetManyUsers(ctx context.Context) (*GetManyUsersResponse, error)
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

type GetUserInput struct {
	UserID string `json:"user_id"`
}

// swagger:response getUserResponseForDoctor
type getUserResponseWrapper struct {
	// in: body
	Body GetUserResponse
}

// swagger:model GetUserResponseForDoctor
type GetUserResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) GetUser(ctx context.Context, input GetUserInput) (*GetUserResponse, error) {
	if input.UserID == auth.GetCurrentUser(ctx).ID {
		return nil, herodot.ErrForbidden.WithReason("DOCTOR: Attempt to view own patient profile")
	}

	user, err := s.users.GetOne(ctx, domain.GetUserInput{
		UserID: input.UserID,
	})
	if err != nil {
		return nil, err
	}

	return &GetUserResponse{
		User: user,
	}, nil
}

// swagger:response getManyUsersResponseForDoctor
type getManyUsersResponseWrapper struct {
	// in: body
	Body GetManyUsersResponse
}

// swagger:model GetManyUsersResponseForDoctor
type GetManyUsersResponse struct {
	Users []*domain.User `json:"users"`
}

func (s *service) GetManyUsers(ctx context.Context) (*GetManyUsersResponse, error) {
	users, err := s.users.GetMany(ctx, domain.GetManyUsersInput{
		UserID: auth.GetCurrentUser(ctx).ID,
	})
	if err != nil {
		return nil, err
	}

	return &GetManyUsersResponse{
		Users: users,
	}, nil
}
