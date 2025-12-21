package users

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/users/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/users/domain"
)

type Service interface {
	GetUser(ctx context.Context, input GetUserInput) (*GetUserResponse, error)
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

// swagger:response getUserResponseForAdmin
type getUserResponseWrapper struct {
	// in: body
	Body GetUserResponse
}

// swagger:model GetUserResponseForAdmin
type GetUserResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) GetUser(ctx context.Context, input GetUserInput) (*GetUserResponse, error) {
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
