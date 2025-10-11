package domain

import (
	"context"

	"github.com/ory/herodot"
)

type UserOrganizationsRepository interface {
	GetMany(ctx context.Context, input GetManyUserOrganizationsInput) ([]*UserOrganization, error)
}

type UserOrganization struct{}

type GetManyUserOrganizationsInput struct {
	OrganizationID string
}

var (
	ErrUserOrganizationNotFound = herodot.ErrNotFound.WithReason("DATABASE: UserOrganization not found")
)
