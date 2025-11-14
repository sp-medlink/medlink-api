package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/user/auth/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/auth/domain"
	"github.com/sp-medlink/medlink-api/pkg/jwthelper"
)

type Service interface {
	AuthenticateRequest(ctx context.Context, input AuthenticateInput) (*AuthenticateResponse, error)
}

type service struct {
	users     domain.UsersRepository
	jwtTokens domain.AccessTokensRepository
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

func WithJWTClient(jwt *jwthelper.Client) option {
	return func(d *service) {
		d.jwtTokens = adapters.NewAccessTokensRepositoryJWT(jwt)
	}
}

type AuthenticateInput struct {
	Token string `json:"token"`
}

type AuthenticateResponse struct {
	User *domain.User `json:"user"`
}

func (s *service) AuthenticateRequest(ctx context.Context, input AuthenticateInput) (*AuthenticateResponse, error) {
	claims, err := s.jwtTokens.ParseToken(ctx, domain.ParseTokenInput{
		Token: input.Token,
	})
	if err != nil {
		return nil, herodot.ErrUnauthorized.WithReason(err.Error())
	}

	user, err := s.users.GetOne(ctx, domain.GetUserInput{ID: claims.UserID})
	if err != nil {
		if errors.Is(err, domain.ErrUserNotFound) {
			return nil, herodot.ErrUnauthorized.WithReason(domain.ErrUserNotFound.Reason())
		}

		return nil, err
	}

	return &AuthenticateResponse{User: user}, nil
}

type contextKey string

var (
	ContextKeyUser = contextKey("user")
)

func GetCurrentUser(ctx context.Context) *domain.User {
	user, ok := ctx.Value(ContextKeyUser).(*domain.User)
	if !ok {
		return nil
	}

	return user
}
