package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type ChatMessagesRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.ChatMessagesRepository = (*ChatMessagesRepositoryPg)(nil)

func NewChatMessagesRepositoryPg(pg *pgxpool.Pool) *ChatMessagesRepositoryPg {
	return &ChatMessagesRepositoryPg{pg: pg}
}

func (r *ChatMessagesRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateChatMessageInput) (string, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.CreateReturning[string](ctx, trans, createChatMessage(input))
}

func createChatMessage(input domain.CreateChatMessageInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("chat_messages").
		SetMap(squirrel.Eq{
			"chat_id":      input.ChatID,
			"sender_id":    input.SenderID,
			"text_content": input.TextContent,
		}).Suffix("RETURNING id")
}

func (r *ChatMessagesRepositoryPg) GetOne(ctx context.Context, input domain.GetChatMessageInput) (*domain.ChatMessage, error) {
	msg, err := pgxhelper.NewRL[domain.ChatMessage](domain.ErrChatMsgNotFound).GetOne(ctx, r.pg, selectChatMessage(input))
	if err != nil {
		return nil, err
	}

	return &msg, nil
}

func selectChatMessage(input domain.GetChatMessageInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"cm.id",
		"cm.chat_id",
		"cm.sender_id",
		"cm.text_content",
		"cm.created_at",
		"cm.updated_at",
	).From("chat_messages cm")

	stmt = stmt.Where(squirrel.Eq{"cm.id": input.ChatMessageID})

	return stmt
}

func (r *ChatMessagesRepositoryPg) GetMany(ctx context.Context, input domain.GetManyChatMessagesInput) ([]*domain.ChatMessage, error) {
	msgs, err := pgxhelper.NewRL[domain.ChatMessage](domain.ErrChatMsgNotFound).GetMany(ctx, r.pg, selectManyChatMessages(input))
	if err != nil {
		return nil, err
	}

	return msgs, nil
}

func selectManyChatMessages(input domain.GetManyChatMessagesInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"cm.id",
		"cm.chat_id",
		"cm.sender_id",
		"cm.text_content",
		"cm.created_at",
		"cm.updated_at",
	).From("chat_messages cm")

	stmt = stmt.Where(squirrel.Eq{"cm.chat_id": input.ChatID})

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}

func (r *ChatMessagesRepositoryPg) Update(ctx context.Context, input domain.UpdateChatMessageInput) error {
	return pgxhelper.Update(ctx, r.pg, updateChatMessage(input))
}

func updateChatMessage(input domain.UpdateChatMessageInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("chat_messages").
		SetMap(squirrel.Eq{
			"text_content": input.TextContent,
			"updated_at":   time.Now(),
		}).
		Where(squirrel.Eq{"id": input.ChatMessageID})
}

func (r *ChatMessagesRepositoryPg) Delete(ctx context.Context, input domain.DeleteChatMessageInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteChatMessage(input))
}

func deleteChatMessage(input domain.DeleteChatMessageInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("chat_messages").
		Where(squirrel.Eq{"id": input.ChatMessageID})
}
