package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/mydocprofile/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type UserRolesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UserRolesRepository = (*UserRolesRepositoryPg)(nil)

func NewUserRolesRepositoryPg(pg *pgxpool.Pool) *UserRolesRepositoryPg {
	return &UserRolesRepositoryPg{pg: pg}
}

func (r *UserRolesRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateUserRoleInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	if err := pgxhelper.Create(ctx, trans, createUserRole(input)); err != nil {
		return err
	}

	return nil
}

func createUserRole(input domain.CreateUserRoleInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("users_roles").
		SetMap(squirrel.Eq{
			"user_id": input.UserID,
			"role_id": input.RoleID,
		})
}

func (r *UserRolesRepositoryPg) GetOne(ctx context.Context, tx pgx.Tx, input domain.GetUserRoleInput) (*domain.UserRole, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	userRole, err := pgxhelper.NewRL[domain.UserRole](domain.ErrUserRoleNotFound).GetOne(ctx, trans, selectUserRole(input))
	if err != nil {
		return nil, err
	}

	return &userRole, nil
}

func selectUserRole(input domain.GetUserRoleInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"ur.user_id",
		"ur.role_id",
		"ur.created_at",
		"ur.updated_at",
	).From("users_roles ur")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"ur.user_id": input.UserID},
		squirrel.Eq{"ur.role_id": input.RoleID},
	})

	return stmt
}

func (r *UserRolesRepositoryPg) Delete(ctx context.Context, tx pgx.Tx, input domain.DeleteUserRoleInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Delete(ctx, trans, deleteUserRole(input))
}

func deleteUserRole(input domain.DeleteUserRoleInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("users_roles").
		Where(squirrel.And{
			squirrel.Eq{"ur.user_id": input.UserID},
			squirrel.Eq{"ur.role_id": input.RoleID},
		})
}
