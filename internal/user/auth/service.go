package auth

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/ory/herodot"
	adapters2 "github.com/sp-medlink/medlink-api/internal/user/auth/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/user/auth/domain"
	"github.com/sp-medlink/medlink-api/pkg/jwthelper"
)

type Service interface {
	AuthenticateRequest(ctx context.Context, input AuthenticateInput) (*AuthenticateResponse, error)
}

type service struct {
	users     domain2.UsersRepository
	jwtTokens domain2.AccessTokensRepository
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
		d.users = adapters2.NewUsersRepositoryPg(pg)
	}
}

func WithJWTClient(jwt *jwthelper.Client) option {
	return func(d *service) {
		d.jwtTokens = adapters2.NewAccessTokensRepositoryJWT(jwt)
	}
}

type AuthenticateInput struct {
	Token string `json:"token"`
}

type AuthenticateResponse struct {
	User *domain2.User `json:"user"`
}

func (s *service) AuthenticateRequest(ctx context.Context, input AuthenticateInput) (*AuthenticateResponse, error) {
	claims, err := s.jwtTokens.ParseToken(ctx, domain2.ParseTokenInput{
		Token: input.Token,
	})
	if err != nil {
		return nil, herodot.ErrUnauthorized.WithReason(err.Error())
	}

	user, err := s.users.GetOne(ctx, domain2.GetUserInput{ID: claims.UserID})
	if err != nil {
		if errors.Is(err, domain2.ErrUserNotFound) {
			return nil, herodot.ErrUnauthorized.WithReason(domain2.ErrUserNotFound.Reason())
		}

		return nil, err
	}

	return &AuthenticateResponse{User: user}, nil
}

type contextKey string

var (
	ContextKeyUser = contextKey("user")
)

func GetCurrentUser(ctx context.Context) *domain2.User {
	user, ok := ctx.Value(ContextKeyUser).(*domain2.User)
	if !ok {
		return nil
	}

	return user
}
