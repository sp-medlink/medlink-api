package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/organizations"
)

type OrganizationsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrganizationInput) (string, error)
	GetOne(ctx context.Context, input GetOrganizationInput) (*organizations.Organization, error)
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*organizations.Organization, error)
	Update(ctx context.Context, input UpdateOrganizationInput) error
	Delete(ctx context.Context, input DeleteOrganizationInput) error
	SetActiveStatus(ctx context.Context, tx pgx.Tx, input SetOrganizationActiveStatusInput) error
}

type CreateOrganizationInput struct {
	AvatarPath   string
	Name         string
	UIN          string
	Address      string
	PhoneNumber  string
	LaunchDate   string
	WorkingHours string
}

type GetOrganizationInput struct {
	OrganizationID string
}

type GetManyOrganizationsInput struct {
	AdminID string
}

type UpdateOrganizationInput struct {
	OrganizationID string
	AvatarPath     string
	Name           string
	UIN            string
	Address        string
	PhoneNumber    string
	LaunchDate     string
	WorkingHours   string
}

type DeleteOrganizationInput struct {
	OrganizationID string
}

type SetOrganizationActiveStatusInput struct {
	OrganizationID string
	IsActive       bool
}

var (
	ErrOrgExists = herodot.ErrConflict.WithReason("DATABASE: Organization exists")
)
