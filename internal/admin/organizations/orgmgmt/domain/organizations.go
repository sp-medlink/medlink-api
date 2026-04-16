package domain

import (
	"context"

	"github.com/sp-medlink/medlink-api/internal/admin/models"
)

type OrganizationsRepository interface {
	GetOne(ctx context.Context, input GetOrganizationInput) (*models.Organization, error)
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*models.Organization, error)
	Delete(ctx context.Context, input DeleteOrganizationInput) error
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

type SetOrganizationStatusInput struct {
	OrganizationID string
	IsActive       bool
}
