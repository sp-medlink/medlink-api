package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/chats/domain"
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

func (r *ChatsRepositoryPg) Create(ctx context.Context, input domain.CreateChatInput) (string, error) {
	chatId, err := pgxhelper.CreateReturning[string](ctx, r.pg, createChat(input))
	if err != nil {
		return "", err
	}

	return chatId, nil
}

func createChat(input domain.CreateChatInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("chats").
		SetMap(squirrel.Eq{
			"user_id":        input.UserID,
			"doctor_dept_id": input.DoctorDepartmentID,
		}).Suffix("RETURNING id")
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
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"MAX(cm.created_at)",
		"c.created_at",
		"c.updated_at",
	).From("chats c").
		Join("doctors_departments dd ON dd.id = a.doctor_dept_id").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		LeftJoin("chat_messages cm ON cm.chat_id = c.id")

	stmt = stmt.Where(squirrel.Eq{"c.id": input.ChatID}).GroupBy(
		"c.id",
		"c.user_id",
		"c.doctor_dept_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"c.created_at",
		"c.updated_at",
	)

	return stmt
}

func (r *ChatsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyChatsInput) ([]*models.Chat, error) {
	chats, err := pgxhelper.NewRL[models.Chat](models.ErrChatNotFound).GetMany(ctx, r.pg, selectManyChats(input))
	if err != nil {
		return nil, err
	}

	return chats, nil
}

func selectManyChats(input domain.GetManyChatsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"c.id",
		"c.user_id",
		"c.doctor_dept_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"MAX(cm.created_at)",
		"c.created_at",
		"c.updated_at",
	).From("chats c").
		Join("doctors_departments dd ON dd.id = c.doctor_dept_id").
		Join("doctors doc ON doc.id = dd.doctor_id").
		Join("users u ON u.id = doc.user_id").
		LeftJoin("chat_messages cm ON cm.chat_id = c.id")

	stmt = stmt.Where(squirrel.Eq{"c.user_id": input.UserID}).GroupBy(
		"c.id",
		"c.user_id",
		"c.doctor_dept_id",
		"u.avatar_path",
		"u.first_name",
		"u.last_name",
		"c.created_at",
		"c.updated_at",
	)

	if input.OrderBy != "" {
		stmt = stmt.OrderBy(input.OrderBy)
	}

	return stmt
}

func (r *ChatsRepositoryPg) Delete(ctx context.Context, input domain.DeleteChatInput) error {
	return pgxhelper.Delete(ctx, r.pg, deleteChat(input))
}

func deleteChat(input domain.DeleteChatInput) squirrel.DeleteBuilder {
	return pgxhelper.Builder.
		Delete("chats").
		Where(squirrel.Eq{"id": input.ChatID})
}
