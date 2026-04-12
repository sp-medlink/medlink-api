package users

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/admin/users/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/users/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	GetUser(ctx context.Context, input GetUserInput) (*GetUserResponse, error)
	GetManyUsers(ctx context.Context) (*GetManyUsersResponse, error)
	DeleteUser(ctx context.Context, input DeleteUserInput) error
}

type service struct {
	pg            *pgxpool.Pool
	users         domain.UsersRepository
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
		d.pg = pg
		d.users = adapters.NewUsersRepositoryPg(pg)
		d.organizations = adapters.NewOrganizationsRepositoryPg(pg)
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
	if input.UserID == auth.GetCurrentUser(ctx).ID {
		return nil, herodot.ErrForbidden.WithReason("ADMIN: Attempt to view own patient profile")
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

// swagger:response getManyUsersResponseForAdmin
type getManyUsersResponseWrapper struct {
	// in: body
	Body GetManyUsersResponse
}

// swagger:model GetManyUsersResponseForAdmin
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

type DeleteUserInput struct {
	UserID string `json:"user_id"`
}

func (s *service) DeleteUser(ctx context.Context, input DeleteUserInput) error {
	if input.UserID == auth.GetCurrentUser(ctx).ID {
		return herodot.ErrForbidden.WithReason("ADMIN: Attempt to delete own patient profile")
	}

	_, err := s.users.GetOne(ctx, domain.GetUserInput{
		UserID: input.UserID,
	})
	if err != nil {
		return err
	}

	return pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.organizations.DeleteMany(ctx, tx, domain.DeleteManyOrganizationsInput{
			Subquery: pgxhelper.Builder.
				Select("oa.org_id").
				From("orgs_admins oa").
				Where(squirrel.Eq{"oa.admin_id": input.UserID}).
				GroupBy("oa.org_id").
				Having("COUNT(*) = 1"),
		}); err != nil {
			return err
		}

		if err := s.users.Delete(ctx, tx, domain.DeleteUserInput{
			UserID: input.UserID,
		}); err != nil {
			return err
		}

		return nil
	})
}
