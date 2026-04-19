package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ChatsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ChatsRepository = (*ChatsRepositoryPg)(nil)

func NewChatsRepositoryPg(pg *pgxpool.Pool) *ChatsRepositoryPg {
	return &ChatsRepositoryPg{pg: pg}
}

func (r *ChatsRepositoryPg) GetOne(ctx context.Context, input domain.GetChatInput) (*domain.Chat, error) {
	chat, err := pgxhelper.NewRL[domain.Chat](domain.ErrChatNotFound).GetOne(ctx, r.pg, selectChat(input))
	if err != nil {
		return nil, err
	}

	return &chat, nil
}

func selectChat(input domain.GetChatInput) squirrel.SelectBuilder {
	stmt := selectChatQuery()

	stmt = stmt.Where(squirrel.Eq{"c.id": input.ChatID})

	return stmt
}

func selectChatQuery() squirrel.SelectBuilder {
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
