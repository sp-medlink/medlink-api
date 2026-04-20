package audit

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/admin/audit/adapters"
	"github.com/sp-medlink/medlink-api/internal/admin/audit/domain"
)

type Service interface {
	GetManyAuditLogs(ctx context.Context, input GetManyAuditLogsInput) (*GetManyAuditLogsResponse, error)
}

type service struct {
	entries domain.AuditLogsRepository
}

var _ Service = (*service)(nil)

func NewService(opts ...option) *service {
	svc := &service{}
	for _, opt := range opts {
		opt(svc)
	}
	return svc
}

type option func(*service)

func WithPostgres(pg *pgxpool.Pool) option {
	return func(s *service) {
		s.entries = adapters.NewAuditLogsRepositoryPg(pg)
	}
}

type GetManyAuditLogsInput struct {
	Limit   int    `json:"limit"`
	Action  string `json:"action"`
	ActorID string `json:"actor_id"`
}

// swagger:response getManyAuditLogsResponse
type getManyAuditLogsResponseWrapper struct {
	// in: body
	Body GetManyAuditLogsResponse
}

// swagger:model
type GetManyAuditLogsResponse struct {
	Entries []*domain.Entry `json:"entries"`
}

func (s *service) GetManyAuditLogs(ctx context.Context, input GetManyAuditLogsInput) (*GetManyAuditLogsResponse, error) {
	entries, err := s.entries.GetMany(ctx, domain.GetManyInput{
		Limit:   input.Limit,
		Action:  input.Action,
		ActorID: input.ActorID,
	})
	if err != nil {
		return nil, err
	}
	return &GetManyAuditLogsResponse{Entries: entries}, nil
}
