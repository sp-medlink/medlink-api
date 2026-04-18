package chats

import (
	"github.com/Masterminds/squirrel"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

func SelectChat() squirrel.SelectBuilder {
	return pgxhelper.Builder.Select(
		"c.id",
		"c.user_id",
		"c.doctor_dept_id",
		"doc.user_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"COALESCE(MAX(cm.created_at), c.created_at) AS last_message_created_at",
		"c.created_at",
		"c.updated_at",
	).From("chats c").
		Join("doctors_departments dd ON dd.id = c.doctor_dept_id").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		LeftJoin("chat_messages cm ON cm.chat_id = c.id").
		GroupBy(
			"c.id",
			"c.user_id",
			"c.doctor_dept_id",
			"doc.user_id",
			"u.avatar_path",
			"u.first_name",
			"u.last_name",
			"c.created_at",
			"c.updated_at",
		)
}
