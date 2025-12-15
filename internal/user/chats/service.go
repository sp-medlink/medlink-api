package chats

import (
	"context"
	"errors"

	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/doctor/authdoc"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/chats/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/chats/domain"
)

type Service interface {
	CreateChat(ctx context.Context, input CreateChatInput) (*CreateChatResponse, error)
	GetManyChats(ctx context.Context) (*GetManyChatsResponse, error)
	GetChat(ctx context.Context, input GetChatInput) (*GetChatResponse, error)
	DeleteChat(ctx context.Context, input DeleteChatInput) error
	SendChatMessage(ctx context.Context, input SendChatMessageInput) error
	GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error)
	UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) error
	DeleteChatMessage(ctx context.Context, input DeleteChatMessageInput) error
}

type service struct {
	chats        domain.ChatsRepository
	chatMessages domain.ChatMessagesRepository
	doctors      domain.DoctorsRepository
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
		d.chatMessages = adapters.NewChatMessagesRepositoryPg(pg)
		d.doctors = adapters.NewDoctorsRepositoryPg(pg)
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
	doctor, err := s.doctors.GetOne(ctx, domain.GetDoctorInput{DoctorDepartmentID: input.DoctorDepartmentID})
	if err != nil {
		return nil, err
	}

	if doctor.DoctorID == authdoc.GetCurrentDoctorID(ctx) {
		return nil, domain.ErrInvalidDoctor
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

// swagger:model UserDeleteChatInput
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

// swagger:model UserSendChatMessageInput
type SendChatMessageInput struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

func (s *service) SendChatMessage(ctx context.Context, input SendChatMessageInput) error {
	return s.chatMessages.Create(ctx, domain.CreateChatMessageInput{
		ChatID:   input.ChatID,
		SenderID: auth.GetCurrentUser(ctx).ID,
		Content:  input.Text,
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

// swagger:model UserUpdateChatMessageInput
type UpdateChatMessageInput struct {
	MessageID string `json:"message_id"`
	Content   string `json:"content"`
}

func (s *service) UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) error {
	msg, err := s.chatMessages.GetOne(ctx, domain.GetChatMessageInput{ChatMessageID: input.MessageID})
	if err != nil {
		return err
	}

	if msg.SenderID != auth.GetCurrentUser(ctx).ID {
		return domain.ErrInvalidUpdOrDelMsgAttempt
	}

	return s.chatMessages.Update(ctx, domain.UpdateChatMessageInput{
		ChatMessageID: input.MessageID,
		Content:       input.Content,
	})
}

// swagger:model UserDeleteChatMessageInput
type DeleteChatMessageInput struct {
	MessageID string `json:"message_id"`
}

func (s *service) DeleteChatMessage(ctx context.Context, input DeleteChatMessageInput) error {
	msg, err := s.chatMessages.GetOne(ctx, domain.GetChatMessageInput{ChatMessageID: input.MessageID})
	if err != nil {
		return err
	}

	if msg.SenderID != auth.GetCurrentUser(ctx).ID {
		return domain.ErrInvalidUpdOrDelMsgAttempt
	}

	return s.chatMessages.Delete(ctx, domain.DeleteChatMessageInput{ChatMessageID: input.MessageID})
}
