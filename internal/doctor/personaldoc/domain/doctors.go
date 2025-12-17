package domain

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
)

type DoctorsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateDoctorInput) (string, error)
	GetOne(ctx context.Context, input GetDoctorInput) (*Doctor, error)
}

// swagger:model MyProfileInfoForDoctor
type Doctor struct {
	ID         string    `json:"id"`
	UserID     string    `json:"user_id"`
	AvatarPath string    `json:"avatar_path"`
	FirstName  string    `json:"first_name"`
	LastName   string    `json:"last_name"`
	Experience string    `json:"experience"`
	CreatedAt  time.Time `json:"created_at"`
	UpdatedAt  time.Time `json:"updated_at"`
}

type CreateDoctorInput struct {
	UserID     string
	Experience string
}

type GetDoctorInput struct {
	UserID string
}

var (
	ErrDocExists   = herodot.ErrConflict.WithReason("DATABASE: Doctor exists")
	ErrDocNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor not found")
)
