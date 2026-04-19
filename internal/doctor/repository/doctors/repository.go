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
		"d.license_number",
		"d.license_country",
		"d.license_issued_at",
		"d.license_expires_at",
		"d.verification_status",
		"d.verified_by",
		"d.verified_at",
		"d.rejection_reason",
	).From("doctors d").
		Join("users u ON d.user_id = u.id")
}
