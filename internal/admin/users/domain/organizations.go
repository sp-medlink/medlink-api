package domain

import (
	"context"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
)

type OrganizationsRepository interface {
	DeleteMany(ctx context.Context, tx pgx.Tx, input DeleteManyOrganizationsInput) error
}

type DeleteManyOrganizationsInput struct {
	Subquery squirrel.SelectBuilder
}
