package domain

import (
	"context"
	"time"
)

type AccessTokensRepository interface {
	CreateToken(ctx context.Context, input CreateTokenInput) (string, error)
}

const JWTTokenTTL = time.Hour * 24

type CreateTokenInput struct {
	UserID string `json:"uid"`
}
