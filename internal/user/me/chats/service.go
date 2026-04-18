package chats

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/chats/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/chats/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/chats"
	"github.com/sp-medlink/medlink-api/internal/user/repository/docdepts"
)

type Service interface {
	CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error)
	GetManyChats(ctx context.Context) (*GetManyChatsResponse, error)
	GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error)
	DeleteChat(ctx context.Context, input DeleteChatInput) error
}

type service struct {
	chats             domain.ChatsRepository
	doctorDepartments domain.DoctorDepartmentsRepository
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
		d.doctorDepartments = adapters.NewDoctorDepartmentsRepositoryPg(pg)
	}
}

type getChatInput struct {
	UserID string `json:"user_id"`
	ChatID string `json:"chat_id"`
}

func (s *service) getChat(ctx context.Context, input getChatInput) (*chats.Chat, error) {
	chat, err := s.chats.GetOne(ctx, domain.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	if chat.UserID != input.UserID {
		return nil, chats.ErrChatNotFound
	}

	return chat, nil
}

// swagger:parameters createChat
type createChatParams struct {
	// in: body
	// required: true
	Body CreateChatInput
}

// swagger:model
type CreateChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response createChatResponse
type createChatResponseWrapper struct {
	// in: body
	Body CreateChatResponse
}

// swagger:model
type CreateChatResponse struct {
	ChatID string `json:"chat_id"`
}

func (s *service) CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrInvalidChatAttempt
	}
	if !docDep.IsActive || !docDep.IsEnabled {
		return nil, docdepts.ErrDocDepNotFound
	}

	chatId, err := s.chats.Create(ctx, domain.CreateChatInput{
		UserID:             auth.GetCurrentUser(ctx).ID,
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

// swagger:response getManyChatsResponseForUser
type getManyChatsResponseWrapper struct {
	// in: body
	Body GetManyChatsResponse
}

// swagger:model GetManyChatsResponseForUser
type GetManyChatsResponse struct {
	Chats []*chats.Chat `json:"chats"`
}

func (s *service) GetManyChats(ctx context.Context) (*GetManyChatsResponse, error) {
	chats, err := s.chats.GetMany(ctx, domain.GetManyChatsInput{
		UserID:  auth.GetCurrentUser(ctx).ID,
		OrderBy: "ORDER BY COALESCE(MAX(cm.created_at), c.created_at) DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyChatsResponse{Chats: chats}, nil
}

type GetChatInput struct {
	ChatID string `json:"chat_id"`
}

// swagger:response getChatResponseForUser
type getChatResponseWrapper struct {
	// in: body
	Body GetChatResponse
}

// swagger:model GetChatResponseForUser
type GetChatResponse struct {
	Chat *chats.Chat `json:"chat"`
}

func (s *service) GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error) {
	chat, err := s.getChat(ctx, getChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	return &GetChatResponse{Chat: chat}, nil
}

type DeleteChatInput struct {
	ChatID string `json:"chat_id"`
}

func (s *service) DeleteChat(ctx context.Context, input DeleteChatInput) error {
	_, err := s.getChat(ctx, getChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return err
	}

	return s.chats.Delete(ctx, domain.DeleteChatInput{ChatID: input.ChatID})
}
