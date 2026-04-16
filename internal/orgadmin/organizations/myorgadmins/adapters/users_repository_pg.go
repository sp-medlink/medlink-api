package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/models"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type UsersRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UsersRepository = (*UsersRepositoryPg)(nil)

func NewUsersRepositoryPg(pg *pgxpool.Pool) *UsersRepositoryPg {
	return &UsersRepositoryPg{pg: pg}
}

func (r *UsersRepositoryPg) GetOne(ctx context.Context, input domain.GetUserInput) (*models.User, error) {
	user, err := pgxhelper.NewRL[models.User](models.ErrUserNotFound).GetOne(ctx, r.pg, selectUser(input))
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
		"u.created_at",
		"u.updated_at",
	).From("users u")

	stmt = pgxhelper.SelectWhereEq(stmt, "u.id", input.UserID)

	return stmt
}
