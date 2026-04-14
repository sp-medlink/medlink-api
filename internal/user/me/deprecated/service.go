package deprecated

import (
	"context"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/deprecated/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/deprecated/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	JoinVideoCall(ctx context.Context, input JoinVideoCallInput) (*JoinVideoCallResponse, error)
	LeaveVideoCall(ctx context.Context, input LeaveVideoCallInput) error
}

type VideoCallService interface {
	GetVideoCall(ctx context.Context, input GetVideoCallInput) (*domain.VideoCall, error)
}

type service struct {
	pg             *pgxpool.Pool
	vcParticipants domain.VCParticipantsRepository
	videoCalls     domain.VideoCallsRepository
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
	return func(d *service) {
		d.pg = pg
		d.vcParticipants = adapters.NewVCParticipantsRepositoryPg(pg)
		d.videoCalls = adapters.NewChatsRepositoryPg(pg)
	}
}

type GetVideoCallInput struct {
	CallID string `json:"call_id"`
}

func (s *service) GetVideoCall(ctx context.Context, input GetVideoCallInput) (*domain.VideoCall, error) {
	call, err := s.videoCalls.GetOne(ctx, domain.GetVideoCallInput{CallID: input.CallID})
	if err != nil {
		return nil, err
	}

	if call.PatientUserID != auth.GetCurrentUser(ctx).ID && call.DoctorUserID != auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrVideoCallNotFound
	}

	return call, nil
}

type JoinVideoCallInput struct {
	CallID string `json:"call_id"`
}

type JoinVideoCallResponse struct {
	CallID string `json:"call_id"`
	Joined bool   `json:"joined"`
}

func (s *service) JoinVideoCall(ctx context.Context, input JoinVideoCallInput) (*JoinVideoCallResponse, error) {
	_, err := s.GetVideoCall(ctx, GetVideoCallInput{CallID: input.CallID})
	if err != nil {
		return nil, err
	}

	// 1) create row in 'vc_participants'
	// 2) check if both users joined. if so -> update 'video_calls': status_id = 2, started_at = NOW

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.vcParticipants.Create(ctx, tx, domain.CreateVCParticipantInput{
			CallID: input.CallID,
			UserID: auth.GetCurrentUser(ctx).ID,
		}); err != nil {
			return err
		}

		parts, err := s.vcParticipants.GetMany(ctx, tx, domain.GetManyVCParticipantsInput{
			CallID:         input.CallID,
			GetActiveUsers: false,
		})
		if err != nil {
			return err
		}

		if len(parts) == 2 {
			if err := s.videoCalls.SetAsActive(ctx, tx, domain.SetVideoCallAsActiveInput{
				CallID:   input.CallID,
				StatusID: 2,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	//s.hub.BroadcastMessageCreated(input.CallID, mappedMsg)

	return &JoinVideoCallResponse{CallID: input.CallID, Joined: true}, nil
}

type LeaveVideoCallInput struct {
	CallID string `json:"call_id"`
}

func (s *service) LeaveVideoCall(ctx context.Context, input LeaveVideoCallInput) error {
	_, err := s.GetVideoCall(ctx, GetVideoCallInput{CallID: input.CallID})
	if err != nil {
		return err
	}

	// 1) set left_at = NOW in 'vc_participants'
	// 2) check if both users left. if so -> update 'video_calls': status_id = 3, ended_at = NOW

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		if err := s.vcParticipants.SetLeftAt(ctx, tx, domain.SetVCParticipantLeftAtInput{
			CallID: input.CallID,
			UserID: auth.GetCurrentUser(ctx).ID,
		}); err != nil {
			return err
		}

		parts, err := s.vcParticipants.GetMany(ctx, tx, domain.GetManyVCParticipantsInput{
			CallID:         input.CallID,
			GetActiveUsers: true,
		})
		if err != nil {
			return err
		}

		if len(parts) == 0 {
			if err := s.videoCalls.SetAsEnded(ctx, tx, domain.SetVideoCallAsEndedInput{
				CallID:   input.CallID,
				StatusID: 3,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return err
	}

	// s.hub.BroadcastMessageUpdated(input.ChatID, msg)

	return nil
}
