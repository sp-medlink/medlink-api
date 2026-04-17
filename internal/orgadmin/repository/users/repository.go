package users

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectUser() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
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
}
