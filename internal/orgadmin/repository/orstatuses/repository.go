package orstatuses

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectORStatus() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"ors.request_id",
		"rst.name",
		"ors.comments",
		"ors.created_at",
		"ors.updated_at",
	).From("or_statuses ors").
		Join("req_status_types rst ON rst.id = ors.status_id")
}
