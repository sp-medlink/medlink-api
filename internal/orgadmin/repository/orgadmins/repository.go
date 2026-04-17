package orgadmins

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectOrgAdmin() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"oa.org_id",
		"u.id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"oa.created_at",
		"oa.updated_at",
	).From("orgs_admins oa").
		Join("users u ON u.id = oa.admin_id")
}
