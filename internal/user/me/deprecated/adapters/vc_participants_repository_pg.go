package adapters

import (
	"context"
	"time"

	"github.com/Masterminds/squirrel"
	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/me/deprecated/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type VCParticipantsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.VCParticipantsRepository = (*VCParticipantsRepositoryPg)(nil)

func NewVCParticipantsRepositoryPg(pg *pgxpool.Pool) *VCParticipantsRepositoryPg {
	return &VCParticipantsRepositoryPg{pg: pg}
}

func (r *VCParticipantsRepositoryPg) Create(ctx context.Context, tx pgx.Tx, input domain.CreateVCParticipantInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Create(ctx, trans, createVCParticipant(input))
}

func createVCParticipant(input domain.CreateVCParticipantInput) squirrel.InsertBuilder {
	return pgxhelper.Builder.
		Insert("vc_participants").
		SetMap(squirrel.Eq{
			"call_id": input.CallID,
			"user_id": input.UserID,
		})
}

func (r *VCParticipantsRepositoryPg) GetOne(ctx context.Context, input domain.GetVCParticipantInput) (*domain.VCParticipant, error) {
	part, err := pgxhelper.NewRL[domain.VCParticipant](domain.ErrVCParticipantNotFound).GetOne(ctx, r.pg, selectVCParticipant(input))
	if err != nil {
		return nil, err
	}

	return &part, nil
}

func selectVCParticipant(input domain.GetVCParticipantInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"vcp.call_id",
		"vcp.user_id",
		"vcp.joined_at",
		"vcp.left_at",
	).From("vc_participants vcp")

	stmt = stmt.Where(squirrel.And{
		squirrel.Eq{"vcp.call_id": input.CallID},
		squirrel.Eq{"vcp.user_id": input.UserID},
	})

	return stmt
}

func (r *VCParticipantsRepositoryPg) GetMany(ctx context.Context, tx pgx.Tx, input domain.GetManyVCParticipantsInput) ([]*domain.VCParticipant, error) {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	parts, err := pgxhelper.NewRL[domain.VCParticipant](domain.ErrVCParticipantNotFound).GetMany(ctx, trans, selectManyVCParticipants(input))
	if err != nil {
		return nil, err
	}

	return parts, nil
}

func selectManyVCParticipants(input domain.GetManyVCParticipantsInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"vcp.call_id",
		"vcp.user_id",
		"vcp.joined_at",
		"vcp.left_at",
	).From("vc_participants vcp")

	stmt = stmt.Where(squirrel.Eq{"vcp.call_id": input.CallID})

	if input.GetActiveUsers {
		stmt = stmt.Where(squirrel.Eq{
			"left_at": nil,
		})
	}

	return stmt
}

func (r *VCParticipantsRepositoryPg) SetLeftAt(ctx context.Context, tx pgx.Tx, input domain.SetVCParticipantLeftAtInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setVCParticipantLeftAt(input))
}

func setVCParticipantLeftAt(input domain.SetVCParticipantLeftAtInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("vc_participants").
		SetMap(squirrel.Eq{
			"left_at": time.Now(),
		}).
		Where(squirrel.And{
			squirrel.Eq{"call_id": input.CallID},
			squirrel.Eq{"user_id": input.UserID},
		})
}
