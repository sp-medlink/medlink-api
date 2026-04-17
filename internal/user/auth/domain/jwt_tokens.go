package domain

import (
	"context"
)

type AccessTokensRepository interface {
	ParseToken(ctx context.Context, input ParseTokenInput) (*TokenClaims, error)
}

type ParseTokenInput struct {
	Token string
}

type TokenClaims struct {
	UserID string `json:"uid"`
}
