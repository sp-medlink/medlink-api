package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/internal/user/models"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ChatsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ChatsRepository = (*ChatsRepositoryPg)(nil)

func NewChatsRepositoryPg(pg *pgxpool.Pool) *ChatsRepositoryPg {
	return &ChatsRepositoryPg{pg: pg}
}

func (r *ChatsRepositoryPg) GetOne(ctx context.Context, input domain.GetChatInput) (*models.Chat, error) {
	chat, err := pgxhelper.NewRL[models.Chat](models.ErrChatNotFound).GetOne(ctx, r.pg, selectChat(input))
	if err != nil {
		return nil, err
	}

	return &chat, nil
}

func selectChat(input domain.GetChatInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"c.id",
		"c.user_id",
		"c.doctor_dept_id",
		"doc.user_id",
		"c.created_at",
		"c.updated_at",
	).From("chats c").
		Join("doctors_departments dd ON dd.id = c.doctor_dept_id").
		Join("doctors doc ON doc.id = dd.doctor_id")

	stmt = stmt.Where(squirrel.Eq{"c.id": input.ChatID})

	return stmt
}
