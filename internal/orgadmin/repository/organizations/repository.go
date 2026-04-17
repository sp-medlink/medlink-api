package organizations

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectOrganization() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"o.id",
		"o.avatar_path",
		"o.name",
		"o.uin",
		"o.address",
		"o.phone_number",
		"o.launch_date",
		"o.working_hours",
		"o.rating",
		"o.is_active",
		"o.created_at",
		"o.updated_at",
	).From("organizations o")
}
