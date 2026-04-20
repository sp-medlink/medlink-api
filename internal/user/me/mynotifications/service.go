package mynotifications

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/mynotifications/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/mynotifications/domain"
)

type Service interface {
	List(ctx context.Context, input ListInput) (*ListResponse, error)
	UnreadCount(ctx context.Context) (*UnreadCountResponse, error)
	MarkRead(ctx context.Context, input MarkReadInput) error
	MarkAllRead(ctx context.Context) error
}

type service struct {
	repo domain.NotificationsRepository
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
		s.repo = adapters.NewNotificationsRepositoryPg(pg)
	}
}

// ==== List ====

type ListInput struct {
	Limit      int  `json:"limit"`
	UnreadOnly bool `json:"unread_only"`
}

// swagger:response listMyNotificationsResponse
type listResponseWrapper struct {
	// in: body
	Body ListResponse
}

// swagger:model
type ListResponse struct {
	Notifications []*domain.Notification `json:"notifications"`
}

func (s *service) List(
	ctx context.Context,
	input ListInput,
) (*ListResponse, error) {
	userID := auth.GetCurrentUser(ctx).ID
	limit := input.Limit
	if limit <= 0 || limit > 200 {
		limit = 50
	}
	rows, err := s.repo.List(ctx, domain.ListInput{
		UserID:     userID,
		Limit:      limit,
		UnreadOnly: input.UnreadOnly,
	})
	if err != nil {
		return nil, err
	}
	return &ListResponse{Notifications: rows}, nil
}

// ==== UnreadCount ====

// swagger:response unreadCountResponse
type unreadCountResponseWrapper struct {
	// in: body
	Body UnreadCountResponse
}

// swagger:model
type UnreadCountResponse struct {
	Unread int `json:"unread"`
}

func (s *service) UnreadCount(ctx context.Context) (*UnreadCountResponse, error) {
	userID := auth.GetCurrentUser(ctx).ID
	n, err := s.repo.UnreadCount(ctx, userID)
	if err != nil {
		return nil, err
	}
	return &UnreadCountResponse{Unread: n}, nil
}

// ==== MarkRead ====

type MarkReadInput struct {
	NotificationID string `json:"notification_id"`
}

func (s *service) MarkRead(ctx context.Context, input MarkReadInput) error {
	userID := auth.GetCurrentUser(ctx).ID
	return s.repo.MarkRead(ctx, domain.MarkReadInput{
		UserID:         userID,
		NotificationID: input.NotificationID,
	})
}

func (s *service) MarkAllRead(ctx context.Context) error {
	userID := auth.GetCurrentUser(ctx).ID
	return s.repo.MarkAllRead(ctx, userID)
}
