package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/login/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type UsersRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.UsersRepository = (*UsersRepositoryPg)(nil)

func NewUsersRepositoryPg(pg *pgxpool.Pool) *UsersRepositoryPg {
	return &UsersRepositoryPg{pg: pg}
}

func (r *UsersRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateUserInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	userId, err := pgxhelper.CreateReturning[string](ctx, trans, createUser(input))
	if err != nil {
		return "", err
	}

	return userId, nil
}

func createUser(input domain.CreateUserInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("users").
		SetMap(squirrel.Eq{
			"avatar_path":  input.AvatarPath,
			"first_name":   input.FirstName,
			"last_name":    input.LastName,
			"iin":          input.IIN,
			"phone_number": input.PhoneNumber,
			"email":        input.Email,
			"password":     input.HashedPassword,
			"birth_date":   input.BirthDate,
			"gender":       input.Gender,
			"address":      input.Address,
		}).Suffix("RETURNING id")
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
		"u.password",
		"u.created_at",
		"u.updated_at",
	).From("users u")

	stmt = stmt.Where(squirrel.Or{
		squirrel.Eq{"email": input.EmailOrPhoneOrIIN},
		squirrel.Eq{"phone_number": input.EmailOrPhoneOrIIN},
		squirrel.Eq{"iin": input.EmailOrPhoneOrIIN},
	})

	return stmt
}
