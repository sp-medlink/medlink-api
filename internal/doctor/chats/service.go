package chats

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/chats/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/chats/domain"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error)
	GetManyChats(ctx context.Context, input GetManyChatsInput) (*GetManyChatsResponse, error)
	GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error)
	DeleteChat(ctx context.Context, input DeleteChatInput) error
}

type service struct {
	chats domain.ChatsRepository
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
		d.chats = adapters.NewChatsRepositoryPg(pg)
	}
}

type CreateChatParams struct {
	UserID string `json:"user_id"`
}

// swagger:model DoctorCreateChatInput
type CreateChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	UserID             string `json:"user_id"`
}

// swagger:model DoctorCreateChatResponse
type CreateChatResponse struct {
	ChatID string `json:"chat_id"`
}

func (s *service) CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error) {
	if input.UserID == auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrInvalidChat
	}

	chatId, err := s.chats.Create(ctx, domain.CreateChatInput{
		UserID:             input.UserID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		var pgErr *pgconn.PgError
		if errors.As(err, &pgErr) {
			if pgErr.Code == "23505" {
				return nil, domain.ErrChatExists
			}
		}

		return nil, err
	}

	return &CreateChatResponse{ChatID: chatId}, nil
}

// swagger:model DoctorGetManyChatsInput
type GetManyChatsInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:model DoctorGetManyChatsResponse
type GetManyChatsResponse struct {
	Chats []*domain.Chat `json:"chats"`
}

func (s *service) GetManyChats(ctx context.Context, input GetManyChatsInput) (*GetManyChatsResponse, error) {
	chats, err := s.chats.GetMany(ctx, domain.GetManyChatsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		OrderBy:            "c.created_at DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyChatsResponse{Chats: chats}, nil
}

// swagger:model DoctorGetChatInput
type GetChatInput struct {
	ChatID string `json:"chat_id"`
}

// swagger:model DoctorGetChatResponse
type GetChatResponse struct {
	Chat *domain.Chat `json:"chat"`
}

func (s *service) GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error) {
	chat, err := s.chats.GetOne(ctx, domain.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	return &GetChatResponse{Chat: chat}, nil
}

// swagger:model DoctorDeleteChatInput
type DeleteChatInput struct {
	ChatID string `json:"chat_id"`
}

func (s *service) DeleteChat(ctx context.Context, input DeleteChatInput) error {
	_, err := s.chats.GetOne(ctx, domain.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return err
	}

	return s.chats.Delete(ctx, domain.DeleteChatInput{ChatID: input.ChatID})
}
