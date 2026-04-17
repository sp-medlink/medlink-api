package departments

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectDepartment() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"d.id",
		"o.id",
		"o.name",
		"d.name",
		"d.code",
		"d.is_enabled",
		"d.is_active",
		"d.created_at",
		"d.updated_at",
	).From("departments d").
		Join("organizations o ON o.id = d.org_id")
}
