package ddrequests

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectDDRequest() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"ddr.id",
		"ddr.doctor_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"dep.id",
		"dep.name",
		"o.id",
		"o.name",
		"ddr.position",
		"ddr.description",
		"ddr.appt_duration_in_minutes",
		"COALESCE(rst.name, 'pending')",
		"ddr.created_at",
		"ddr.updated_at",
	).From("dd_requests ddr").
		Join("doctors doc ON doc.id = ddr.doctor_id").
		Join("users u ON u.id = doc.user_id").
		Join("departments dep ON dep.id = ddr.department_id").
		Join("organizations o ON o.id = dep.org_id").
		LeftJoin("ddr_statuses ddrs ON ddrs.request_id = ddr.id").
		LeftJoin("req_status_types rst ON rst.id = ddrs.status_id")
}
