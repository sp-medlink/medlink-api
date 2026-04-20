package orgrequests

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectOrgRequest() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"orq.id",
		"orq.user_id",
		"orq.avatar_path",
		"orq.name",
		"orq.uin",
		"orq.address",
		"orq.phone_number",
		"orq.launch_date",
		"orq.working_hours",
		"COALESCE(rst.name, 'pending')",
		"orq.created_at",
		"orq.updated_at",
	).From("org_requests orq").
		LeftJoin("or_statuses ors ON ors.request_id = orq.id").
		LeftJoin("req_status_types rst ON rst.id = ors.status_id")
}
