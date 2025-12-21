package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/admins/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type UserRolesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UserRolesRepository = (*UserRolesRepositoryPg)(nil)

func NewUserRolesRepositoryPg(pg *pgxpool.Pool) *UserRolesRepositoryPg {
	return &UserRolesRepositoryPg{pg: pg}
}

func (r *UserRolesRepositoryPg) Create(ctx context.Context, input domain.CreateUserRoleInput) error {
	return pgxhelper.Create(ctx, r.pg, createUserRole(input))
}

func createUserRole(input domain.CreateUserRoleInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("users_roles").
		SetMap(squirrel.Eq{
			"user_id": input.UserID,
			"role_id": input.RoleID,
		})
}

func (r *UserRolesRepositoryPg) GetOne(ctx context.Context, input domain.GetUserRoleInput) (*domain.UserRole, error) {
	user, err := pgxhelper.NewRL[domain.UserRole](domain.ErrUserRoleNotFound).GetOne(ctx, r.pg, selectUserRole(input))
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func selectUserRole(input domain.GetUserRoleInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"ur.role_id",
		"ur.created_at",
		"ur.updated_at",
	).From("users_roles ur").
		Join("users u ON u.id = ur.user_id")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"ur.user_id": input.UserID},
		squirrel.Eq{"ur.role_id": input.RoleID},
	})

	return stmt
}

func (r *UserRolesRepositoryPg) GetMany(ctx context.Context, input domain.GetManyUserRolesInput) ([]*domain.UserRole, error) {
	users, err := pgxhelper.NewRL[domain.UserRole](domain.ErrUserRoleNotFound).GetMany(ctx, r.pg, selectManyUserRoles(input))
	if err != nil {
		return nil, err
	}

	return users, nil
}

func selectManyUserRoles(input domain.GetManyUserRolesInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"ur.role_id",
		"ur.created_at",
		"ur.updated_at",
	).From("users_roles ur").
		Join("users u ON u.id = ur.user_id")

	stmt = pgxhelper.SelectWhereEq(stmt, "ur.role_id", input.RoleID)

	return stmt
}

func (r *UserRolesRepositoryPg) Delete(ctx context.Context, input domain.DeleteUserRoleInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteUserRole(input))
}

func deleteUserRole(input domain.DeleteUserRoleInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("users_roles").
		Where(squirrel.And{
			squirrel.Eq{"user_id": input.UserID},
			squirrel.Eq{"role_id": input.RoleID},
		})
}
