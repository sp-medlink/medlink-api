package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/organizations"
)

type OrganizationsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrganizationInput) (string, error)
	GetOne(ctx context.Context, input GetOrganizationInput) (*organizations.Organization, error)
	GetMany(ctx context.Context, input GetManyOrganizationsInput) ([]*organizations.Organization, error)
	Delete(ctx context.Context, input DeleteOrganizationInput) error
}

// OrgsAdminsRepository lets the platform-admin bootstrap an org's first
// admin at org-creation time (see service.CreateOrganization). Once the
// org exists, further admin management flows through
// `/user/org-admin/organizations/{org_id}/admins` — the platform admin
// does not curate the ongoing admin roster of every tenant.
type OrgsAdminsRepository interface {
	Create(ctx context.Context, tx pgx.Tx, input CreateOrgAdminInput) error
}

// UserRolesRepository is a narrow dependency used only to auto-elevate
// the initial org admin to the `admin` base role when they don't have
// it yet. The general admin-role lifecycle lives in admin/admins.
type UserRolesRepository interface {
	EnsureAdminRole(ctx context.Context, tx pgx.Tx, userID string) error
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

type CreateOrgAdminInput struct {
	OrganizationID string
	AdminID        string
}

type GetOrganizationInput struct {
	OrganizationID string
}

// GetManyOrganizationsInput is intentionally empty: the platform-admin list
// is not scoped to any membership. Kept as a struct (rather than dropped
// entirely) for forward-compat with future filters like search/status.
type GetManyOrganizationsInput struct{}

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

var (
	// ErrOrgExists is returned when the provided UIN (or other unique
	// constraint) already exists on `organizations`.
	ErrOrgExists = herodot.ErrConflict.WithReason("DATABASE: Organization exists")

	// ErrInitialAdminNotFound is returned when the `initial_admin_user_id`
	// in CreateOrganizationInput does not correspond to an existing user
	// row (detected via FK violation on users_roles / orgs_admins).
	ErrInitialAdminNotFound = herodot.ErrNotFound.WithReason("ADMIN: Initial admin user not found")
)
