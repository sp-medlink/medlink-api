package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/chats"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ChatsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ChatsRepository = (*ChatsRepositoryPg)(nil)

func NewChatsRepositoryPg(pg *pgxpool.Pool) *ChatsRepositoryPg {
	return &ChatsRepositoryPg{pg: pg}
}

func (r *ChatsRepositoryPg) GetOne(ctx context.Context, input domain.GetChatInput) (*chats.Chat, error) {
	chat, err := pgxhelper.NewRL[chats.Chat](chats.ErrChatNotFound).GetOne(ctx, r.pg, selectChat(input))
	if err != nil {
		return nil, err
	}

	return &chat, nil
}

func selectChat(input domain.GetChatInput) squirrel.SelectBuilder {
	stmt := chats.SelectChat()

	stmt = stmt.Where(squirrel.Eq{"c.id": input.ChatID})

	return stmt
}
