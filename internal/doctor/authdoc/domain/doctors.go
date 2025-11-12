package domain

import (
	"context"

	"github.com/ory/herodot"
)

type DoctorsRepository interface {
	GetOne(ctx context.Context, input GetDoctorInput) (*Doctor, error)
}

type Doctor struct {
	ID         string `json:"id"`
	UserID     string `json:"user_id"`
	FirstName  string `json:"first_name"`
	LastName   string `json:"last_name"`
	Experience string `json:"experience"`
	CreatedAt  string `json:"created_at"`
	UpdatedAt  string `json:"updated_at"`
}

type GetDoctorInput struct {
	UserID string
}

var (
	ErrDocExists   = herodot.ErrConflict.WithReason("DATABASE: Doctor exists")
	ErrDocNotFound = herodot.ErrNotFound.WithReason("DATABASE: Doctor not found")
)
