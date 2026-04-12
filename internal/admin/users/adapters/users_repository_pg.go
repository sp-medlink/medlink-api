package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/users/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type UsersRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UsersRepository = (*UsersRepositoryPg)(nil)

func NewUsersRepositoryPg(pg *pgxpool.Pool) *UsersRepositoryPg {
	return &UsersRepositoryPg{pg: pg}
}

func (r *UsersRepositoryPg) GetOne(ctx context.Context, input domain.GetUserInput) (*domain.User, error) {
	user, err := pgxhelper.NewRL[domain.User](domain.ErrUserNotFound).GetOne(ctx, r.pg, selectUser(input))
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func selectUser(input domain.GetUserInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"u.iin",
		"u.phone_number",
		"u.email",
		"u.birth_date",
		"u.gender",
		"u.address",
		"array_agg(r.name)",
		"u.created_at",
		"u.updated_at",
	).From("users u").
		Join("users_roles ur ON u.id = ur.user_id").
		Join("roles r ON ur.role_id = r.id").
		GroupBy(
			"u.id",
			"u.avatar_path",
			"u.first_name",
			"u.last_name",
			"u.iin",
			"u.phone_number",
			"u.email",
			"u.birth_date",
			"u.gender",
			"u.address",
			"u.created_at",
			"u.updated_at",
		)

	stmt = pgxhelper.SelectWhereEq(stmt, "u.id", input.UserID)

	return stmt
}

func (r *UsersRepositoryPg) GetMany(ctx context.Context, input domain.GetManyUsersInput) ([]*domain.User, error) {
	users, err := pgxhelper.NewRL[domain.User](domain.ErrUserNotFound).GetMany(ctx, r.pg, selectManyUsers(input))
	if err != nil {
		return nil, err
	}

	return users, nil
}

func selectManyUsers(input domain.GetManyUsersInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"u.iin",
		"u.phone_number",
		"u.email",
		"u.birth_date",
		"u.gender",
		"u.address",
		"array_agg(r.name)",
		"u.created_at",
		"u.updated_at",
	).From("users u").
		Join("users_roles ur ON u.id = ur.user_id").
		Join("roles r ON ur.role_id = r.id").
		GroupBy(
			"u.id",
			"u.avatar_path",
			"u.first_name",
			"u.last_name",
			"u.iin",
			"u.phone_number",
			"u.email",
			"u.birth_date",
			"u.gender",
			"u.address",
			"u.created_at",
			"u.updated_at",
		)

	stmt = stmt.Where(squirrel.NotEq{"u.id": input.UserID})

	return stmt
}

func (r *UsersRepositoryPg) Delete(ctx context.Context, tx pgx.Tx, input domain.DeleteUserInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Delete(ctx, trans, deleteUser(input))
}

func deleteUser(input domain.DeleteUserInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("users").
		Where(squirrel.Eq{"id": input.UserID})
}
