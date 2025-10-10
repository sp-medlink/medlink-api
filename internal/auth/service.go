package auth

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/auth/adapters"
	"github.com/sp-medlink/medlink-api/internal/auth/domain"
	"github.com/sp-medlink/medlink-api/pkg/jwthelper"
)

type Service interface {
	SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error)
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

/*
func WithPostgres(pg *pgxpool.Pool) option {
	return func(d *service) {
		d.users = adapters.NewUsersRepositoryPg(pg)
	}
}
*/

func WithJWTClient(jwt *jwthelper.Client) option {
	return func(d *service) {
		d.jwtTokens = adapters.NewAccessTokensRepositoryJWT(jwt)
	}
}

type SignInInput struct {
	EmailOrPhoneOrIIN string `json:"email_or_phone_or_iin"`
	Password          string `json:"password"`
}

type SignInResponse struct {
	Token     string `json:"token"`
	TokenType string `json:"token_type"`
	ExpiresIn int    `json:"expires_in"`
}

func (s *service) SignIn(ctx context.Context, input SignInInput) (*SignInResponse, error) {
	_, err := s.users.GetOne(ctx, domain.GetUserInput{})
	if err != nil {
		return nil, err
	}

	token, err := s.jwtTokens.CreateToken(ctx, domain.CreateTokenInput{
		//UserID: user.ID,
	})
	if err != nil {
		return nil, err
	}

	return &SignInResponse{
		Token:     token,
		TokenType: "Bearer",
		ExpiresIn: int(domain.JWTTokenTTL.Seconds()),
	}, nil
}
