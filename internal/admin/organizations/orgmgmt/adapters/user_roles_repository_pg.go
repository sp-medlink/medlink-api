package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/organizations/orgmgmt/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

// adminRoleID is the `role_id` for the `admin` base role in `users_roles`.
// Kept in sync with internal/admin/admins which uses the same value.
const adminRoleID = 2

// UserRolesRepositoryPg implements the tiny slice of users_roles writes
// the platform-admin CreateOrganization flow needs: idempotently
// granting the `admin` base role to the user who will become the org's
// first admin. Full admin-role CRUD continues to live in admin/admins.
type UserRolesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UserRolesRepository = (*UserRolesRepositoryPg)(nil)

func NewUserRolesRepositoryPg(pg *pgxpool.Pool) *UserRolesRepositoryPg {
	return &UserRolesRepositoryPg{pg: pg}
}

// EnsureAdminRole grants `(user_id, 2)` in users_roles, no-op if it
// already exists. Any pg error (including FK violation when the user
// doesn't exist) is surfaced to the caller so the outer transaction
// can map it to a domain error.
func (r *UserRolesRepositoryPg) EnsureAdminRole(ctx context.Context, tx pgx.Tx, userID string) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Create(ctx, trans, ensureAdminRole(userID))
}

func ensureAdminRole(userID string) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("users_roles").
		SetMap(squirrel.Eq{
			"user_id": userID,
			"role_id": adminRoleID,
		}).
		Suffix("ON CONFLICT (user_id, role_id) DO NOTHING")
}
