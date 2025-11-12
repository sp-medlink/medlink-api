package adapters

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/user/login/domain"
	"github.com/sp-medlink/medlink-api/pkg/jwthelper"
)

type AccessTokensRepositoryJWT struct {
	jwtClient *jwthelper.Client
}

var _ domain.AccessTokensRepository = (*AccessTokensRepositoryJWT)(nil)

func NewAccessTokensRepositoryJWT(client *jwthelper.Client) *AccessTokensRepositoryJWT {
	return &AccessTokensRepositoryJWT{jwtClient: client}
}

func (r *AccessTokensRepositoryJWT) CreateToken(_ context.Context, input domain.CreateTokenInput) (string, error) {
	return jwthelper.NewTokenString(r.jwtClient, &input, jwthelper.WithExpireIn(domain.JWTTokenTTL))
}

func (r *AccessTokensRepositoryJWT) ParseToken(_ context.Context, input domain.ParseTokenInput) (*domain.TokenClaims, error) {
	return jwthelper.Parse[domain.TokenClaims](r.jwtClient, input.Token)
}
