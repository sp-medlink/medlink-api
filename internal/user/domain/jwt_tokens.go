package domain

import (
	"context"
	"time"
)

type AccessTokensRepository interface {
	CreateToken(ctx context.Context, input CreateTokenInput) (string, error)
	ParseToken(ctx context.Context, input ParseTokenInput) (*TokenClaims, error)
}

const JWTTokenTTL = time.Hour * 24

type CreateTokenInput struct {
	UserID string `json:"uid"`
}

type ParseTokenInput struct {
	Token string
}

type TokenClaims struct {
	UserID string `json:"uid"`
}
