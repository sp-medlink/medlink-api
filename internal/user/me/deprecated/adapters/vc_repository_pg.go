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

type VideoCallsRepositoryPg struct {
	pg *pgxpool.Pool
}

var _ domain.VideoCallsRepository = (*VideoCallsRepositoryPg)(nil)

func NewChatsRepositoryPg(pg *pgxpool.Pool) *VideoCallsRepositoryPg {
	return &VideoCallsRepositoryPg{pg: pg}
}

func (r *VideoCallsRepositoryPg) GetOne(ctx context.Context, input domain.GetVideoCallInput) (*domain.VideoCall, error) {
	chat, err := pgxhelper.NewRL[domain.VideoCall](domain.ErrVideoCallNotFound).GetOne(ctx, r.pg, selectVideoCall(input))
	if err != nil {
		return nil, err
	}

	return &chat, nil
}

func selectVideoCall(input domain.GetVideoCallInput) squirrel.SelectBuilder {
	stmt := pgxhelper.Builder.Select(
		"vc.id",
		"vc.appointment_id",
		"appt.user_id",
		"doc.user_id",
		"vcs.name",
		"vc.started_at",
		"vc.ended_at",
		"vc.created_at",
		"vc.updated_at",
	).From("video_calls vc").
		Join("vc_statuses vcs ON vcs.id = vc.status_id").
		Join("appointments appt ON appt.id = vc.appointment_id").
		Join("doctors_departments dd ON dd.id = appt.doctor_dept_id").
		Join("doctors doc ON doc.id = dd.doctor_id")

	stmt = stmt.Where(squirrel.Eq{"vc.id": input.CallID})

	return stmt
}

func (r *VideoCallsRepositoryPg) SetAsActive(ctx context.Context, tx pgx.Tx, input domain.SetVideoCallAsActiveInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setVideoCallAsActive(input))
}

func setVideoCallAsActive(input domain.SetVideoCallAsActiveInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("video_calls").
		SetMap(squirrel.Eq{
			"status_id":  input.StatusID,
			"started_at": time.Now(),
		}).
		Where(squirrel.Eq{"id": input.CallID})
}

func (r *VideoCallsRepositoryPg) SetAsEnded(ctx context.Context, tx pgx.Tx, input domain.SetVideoCallAsEndedInput) error {
	var trans pgxhelper.Querier = tx
	if trans == nil {
		trans = r.pg
	}

	return pgxhelper.Update(ctx, trans, setVideoCallAsEnded(input))
}

func setVideoCallAsEnded(input domain.SetVideoCallAsEndedInput) squirrel.UpdateBuilder {
	return pgxhelper.Builder.
		Update("video_calls").
		SetMap(squirrel.Eq{
			"status_id": input.StatusID,
			"ended_at":  time.Now(),
		}).
		Where(squirrel.Eq{"id": input.CallID})
}
