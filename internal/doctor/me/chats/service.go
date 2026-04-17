package chats

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/chats/adapters"
	"github.com/sp-medlink/medlink-api/internal/doctor/me/chats/domain"
	"github.com/sp-medlink/medlink-api/internal/doctor/repository/docdepts"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

type Service interface {
	CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error)
	GetManyChats(ctx context.Context, input GetManyChatsInput) (*GetManyChatsResponse, error)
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

type getDoctorDepartmentInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

func (s *service) getDoctorDepartment(ctx context.Context, input getDoctorDepartmentInput) (*docdepts.DoctorDepartment, error) {
	docDep, err := s.doctorDepartments.GetOne(ctx, domain.GetDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if docDep.DoctorID != authdoc.GetCurrentDoctorID(ctx) {
		return nil, docdepts.ErrDocDepNotFound
	}

	if !docDep.IsActive {
		return nil, docdepts.ErrDocDepNotFound
	}

	return docDep, nil
}

type getChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	ChatID             string `json:"chat_id"`
}

func (s *service) getChat(ctx context.Context, input getChatInput) (*domain.Chat, error) {
	chat, err := s.chats.GetOne(ctx, domain.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	if chat.DoctorDepartmentID != input.DoctorDepartmentID {
		return nil, domain.ErrChatNotFound
	}

	return chat, nil
}

type CreateChatParams struct {
	UserID string `json:"user_id"`
}

type CreateChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	UserID             string `json:"user_id"`
}

type CreateChatResponse struct {
	ChatID string `json:"chat_id"`
}

func (s *service) CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if input.UserID == auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrInvalidChatAttempt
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

type GetManyChatsInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:response getManyChatsResponseForDoctor
type getManyChatsResponseWrapper struct {
	// in: body
	Body GetManyChatsResponse
}

// swagger:model GetManyChatsResponseForDoctor
type GetManyChatsResponse struct {
	Chats []*domain.Chat `json:"chats"`
}

func (s *service) GetManyChats(ctx context.Context, input GetManyChatsInput) (*GetManyChatsResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	chats, err := s.chats.GetMany(ctx, domain.GetManyChatsInput{
		DoctorDepartmentID: input.DoctorDepartmentID,
		OrderBy:            "ORDER BY COALESCE(MAX(cm.created_at), c.created_at) DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyChatsResponse{Chats: chats}, nil
}

type GetChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	ChatID             string `json:"chat_id"`
}

// swagger:response getChatResponseForDoctor
type getChatResponseWrapper struct {
	// in: body
	Body GetChatResponse
}

// swagger:model GetChatResponseForDoctor
type GetChatResponse struct {
	Chat *domain.Chat `json:"chat"`
}

func (s *service) GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error) {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	chat, err := s.getChat(ctx, getChatInput{DoctorDepartmentID: input.DoctorDepartmentID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	return &GetChatResponse{Chat: chat}, nil
}

type DeleteChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
	ChatID             string `json:"chat_id"`
}

func (s *service) DeleteChat(ctx context.Context, input DeleteChatInput) error {
	_, err := s.getDoctorDepartment(ctx, getDoctorDepartmentInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return err
	}

	_, err = s.getChat(ctx, getChatInput{DoctorDepartmentID: input.DoctorDepartmentID, ChatID: input.ChatID})
	if err != nil {
		return err
	}

	return s.chats.Delete(ctx, domain.DeleteChatInput{ChatID: input.ChatID})
}
