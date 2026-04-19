package orgrequests

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectOrgRequest() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"or.id",
		"or.user_id",
		"or.avatar_path",
		"or.name",
		"or.uin",
		"or.address",
		"or.phone_number",
		"or.launch_date",
		"or.working_hours",
		"COALESCE(rst.name, 'pending')",
		"or.created_at",
		"or.updated_at",
	).From("org_requests or").
		LeftJoin("or_statuses ors ON ors.request_id = or.id").
		LeftJoin("req_status_types rst ON rst.id = ors.status_id")
}
