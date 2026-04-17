package doctors

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectDoctor() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"d.id",
		"d.user_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"d.education",
		"d.experience",
		"d.created_at",
		"d.updated_at",
	).From("doctors d").
		Join("users u ON d.user_id = u.id")
}
