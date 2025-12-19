package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/myprofile/domain"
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

func (r *UsersRepositoryPg) Update(ctx context.Context, input domain.UpdateUserInput) error {
	err := pgxhelper.Update(ctx, r.pg, updateUser(input))
	if err != nil {
		return err
	}

	return nil
}

func updateUser(input domain.UpdateUserInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("users").
		SetMap(squirrel.Eq{
			"avatar_path":  input.AvatarPath,
			"first_name":   input.FirstName,
			"last_name":    input.LastName,
			"iin":          input.IIN,
			"phone_number": input.PhoneNumber,
			"email":        input.Email,
			"birth_date":   input.BirthDate,
			"gender":       input.Gender,
			"address":      input.Address,
			"updated_at":   time.Now(),
		}).
		Where(squirrel.Eq{"id": input.UserID})
}

func (r *UsersRepositoryPg) Delete(ctx context.Context, input domain.DeleteUserInput) error {
	err := pgxhelper.Delete(ctx, r.pg, deleteAppointment(input))
	if err != nil {
		return err
	}

	return nil
}

func deleteAppointment(input domain.DeleteUserInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("users").
		Where(squirrel.Eq{"id": input.UserID})
}
