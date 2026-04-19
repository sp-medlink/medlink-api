package ddrstatuses

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectDDRStatus() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"ddrs.request_id",
		"rst.name",
		"ddrs.comments",
		"ddrs.created_at",
		"ddrs.updated_at",
	).From("ddr_statuses ddrs").
		Join("req_status_types rst ON rst.id = ddrs.status_id")
}
