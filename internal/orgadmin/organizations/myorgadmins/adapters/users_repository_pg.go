package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/organizations/myorgadmins/domain"
	"github.com/sp-medlink/medlink-api/internal/orgadmin/repository/users"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type UsersRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UsersRepository = (*UsersRepositoryPg)(nil)

func NewUsersRepositoryPg(pg *pgxpool.Pool) *UsersRepositoryPg {
	return &UsersRepositoryPg{pg: pg}
}

func (r *UsersRepositoryPg) GetOne(ctx context.Context, input domain.GetUserInput) (*users.User, error) {
	user, err := pgxhelper.NewRL[users.User](users.ErrUserNotFound).GetOne(ctx, r.pg, selectUser(input))
	if err != nil {
		return nil, err
	}

	return &user, nil
}

func selectUser(input domain.GetUserInput) squirrel.SelectBuilder {
	stmt := users.SelectUser()

	stmt = pgxhelper.SelectWhereEq(stmt, "u.id", input.UserID)

	return stmt
}
