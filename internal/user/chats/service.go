package chats

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/chats/domain"
)

type Service interface {
	CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error)
	GetManyChats(ctx context.Context) (*GetManyChatsResponse, error)
	GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error)
	SendChatMessage(ctx context.Context, input SendChatMessageInput) error
	GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error)
}

type service struct {
	chats        domain.ChatsRepository
	chatMessages domain.ChatMessagesRepository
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
	}
}

// swagger:model UserCreateChatInput
type CreateChatInput struct {
	DoctorDepartmentID string `json:"doctor_department_id"`
}

// swagger:model UserCreateChatResponse
type CreateChatResponse struct {
	ChatID string `json:"chat_id"`
}

func (s *service) CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error) {
	chatId, err := s.chats.Create(ctx, domain.CreateChatInput{
		UserID:             auth.GetCurrentUser(ctx).ID,
		DoctorDepartmentID: input.DoctorDepartmentID,
	})
	if err != nil {
		return nil, err
	}

	return &CreateChatResponse{ChatID: chatId}, nil
}

// swagger:model UserGetManyChatsResponse
type GetManyChatsResponse struct {
	Chats []*domain.Chat `json:"chats"`
}

func (s *service) GetManyChats(ctx context.Context) (*GetManyChatsResponse, error) {
	chats, err := s.chats.GetMany(ctx, domain.GetManyChatsInput{
		UserID:  auth.GetCurrentUser(ctx).ID,
		OrderBy: "c.created_at DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyChatsResponse{Chats: chats}, nil
}

// swagger:model UserGetChatInput
type GetChatInput struct {
	ChatID string `json:"chat_id"`
}

// swagger:model UserGetChatResponse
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

// swagger:model UserSendChatMessageInput
type SendChatMessageInput struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

func (s *service) SendChatMessage(ctx context.Context, input SendChatMessageInput) error {
	return s.chatMessages.Create(ctx, domain.CreateChatMessageInput{
		ChatID:  input.ChatID,
		UserID:  auth.GetCurrentUser(ctx).ID,
		Content: input.Text,
	})
}

// swagger:model UserGetManyChatMessagesInput
type GetManyChatMessagesInput struct {
	ChatID string `json:"chat_id"`
}

// swagger:model UserGetManyChatMessagesResponse
type GetManyChatMessagesResponse struct {
	Messages []*domain.ChatMessage `json:"messages"`
}

func (s *service) GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error) {
	msgs, err := s.chatMessages.GetMany(ctx, domain.GetManyChatMessagesInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}
	
	return &GetManyChatMessagesResponse{Messages: msgs}, nil
}
