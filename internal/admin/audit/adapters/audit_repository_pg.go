package adapters

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/audit/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type AuditLogsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.AuditLogsRepository = (*AuditLogsRepositoryPg)(nil)

func NewAuditLogsRepositoryPg(pg *pgxpool.Pool) *AuditLogsRepositoryPg {
	return &AuditLogsRepositoryPg{pg: pg}
}

func (r *AuditLogsRepositoryPg) GetMany(ctx context.Context, input domain.GetManyInput) ([]*domain.Entry, error) {
	stmt := pgxhelper.Builder.Select(
		"al.id",
		"al.actor_id",
		"al.action",
		"al.target_type",
		"al.target_id",
		"al.payload::text",
		"al.created_at",
	).From("audit_logs al").
		OrderBy("al.created_at DESC")

	if input.Action != "" {
		stmt = stmt.Where(squirrel.Eq{"al.action": input.Action})
	}
	if input.ActorID != "" {
		stmt = stmt.Where(squirrel.Eq{"al.actor_id": input.ActorID})
	}

	limit := input.Limit
	if limit <= 0 || limit > 500 {
		limit = 100
	}
	stmt = stmt.Limit(uint64(limit))

	entries, err := pgxhelper.NewRL[domain.Entry](domain.ErrEntryNotFound).GetMany(ctx, r.pg, stmt)
	if err != nil {
		return nil, err
	}
	return entries, nil
}
