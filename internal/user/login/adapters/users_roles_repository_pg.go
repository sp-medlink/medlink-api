package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/login/domain"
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
