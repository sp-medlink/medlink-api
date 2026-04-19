package domain

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/sp-medlink/medlink-api/internal/admin/repository/orgrequests"
)

type OrgRequestsRepository interface {
	GetOne(ctx context.Context, tx pgx.Tx, input GetOrgRequestInput) (*orgrequests.OrgRequest, error)
	GetMany(ctx context.Context, input GetManyOrgRequestsInput) ([]*orgrequests.OrgRequest, error)
}

type CreateOrgRequestInput struct {
	UserID       string
	AvatarPath   string
	Name         string
	UIN          string
	Address      string
	PhoneNumber  string
	LaunchDate   string
	WorkingHours string
}

type GetOrgRequestInput struct {
	RequestID string
}

type GetManyOrgRequestsInput struct {
	UserID string
}

type DeleteOrgRequestInput struct {
	RequestID string
}
