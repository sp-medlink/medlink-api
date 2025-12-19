package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type AttachmentsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AttachmentsRepository = (*AttachmentsRepositoryPg)(nil)

func NewAttachmentsRepositoryPg(pg *pgxpool.Pool) *AttachmentsRepositoryPg {
	return &AttachmentsRepositoryPg{pg: pg}
}

func (r *AttachmentsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateMessageAttachmentInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Create(ctx, trans, createMessageAttachment(input))
}

func createMessageAttachment(input domain.CreateMessageAttachmentInput) squirrel.InsertBuilder {
	stmt := pgxhelper.Builder.
		Insert("message_attachments").
		Columns("message_id", "file_path")

	for _, filePath := range input.FilePaths {
		stmt = stmt.Values(input.MessageID, filePath)
	}

	return stmt
}

func (r *AttachmentsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyMessageAttachmentsInput) ([]*domain.MessageAttachment, error) {
	msgs, err := pgxhelper.NewRL[domain.MessageAttachment](domain.ErrMsgAttachNotFound).GetMany(ctx, r.pg, selectManyMessageAttachments(input))
	if err != nil {
		return nil, err
	}

	return msgs, nil
}

func selectManyMessageAttachments(input domain.GetManyMessageAttachmentsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"ma.id",
		"ma.message_id",
		"ma.file_path",
		"ma.created_at",
		"ma.updated_at",
	).From("message_attachments ma")

	stmt = stmt.Where(squirrel.Eq{"ma.message_id": input.MessageID})

	return stmt
}
