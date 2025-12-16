package chatmsg

import (
	"context"

	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/chatmsg/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/chatmsg/domain"
)

type Service interface {
	SendChatMessage(ctx context.Context, input SendChatMessageInput) (*SendChatMessageResponse, error)
	GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error)
	UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) (*UpdateChatMessageResponse, error)
	DeleteChatMessage(ctx context.Context, input DeleteChatMessageInput) error
}

type service struct {
	hub          *Hub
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
		d.chatMessages = adapters.NewChatMessagesRepositoryPg(pg)
	}
}

func WithWebsockets(hub *Hub) option {
	return func(d *service) {
		d.hub = hub
	}
}

// swagger:model UserSendChatMessageInput
type SendChatMessageInput struct {
	ChatID string `json:"chat_id"`
	Text   string `json:"text"`
}

// swagger:model UserSendChatMessageResponse
type SendChatMessageResponse struct {
	Message *domain.ChatMessage `json:"message"`
}

func (s *service) SendChatMessage(ctx context.Context, input SendChatMessageInput) (*SendChatMessageResponse, error) {
	msgId, err := s.chatMessages.Create(ctx, domain.CreateChatMessageInput{
		ChatID:   input.ChatID,
		SenderID: auth.GetCurrentUser(ctx).ID,
		Content:  input.Text,
	})
	if err != nil {
		return nil, err
	}

	msg, err := s.chatMessages.GetOne(ctx, domain.GetChatMessageInput{ChatMessageID: msgId})
	if err != nil {
		return nil, err
	}

	s.hub.BroadcastMessageCreated(input.ChatID, msg)

	return &SendChatMessageResponse{Message: msg}, nil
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
	Text      string `json:"text"`
}

// swagger:model UserUpdateChatMessageResponse
type UpdateChatMessageResponse struct {
	Message *domain.ChatMessage `json:"message"`
}

func (s *service) UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) (*UpdateChatMessageResponse, error) {
	msg, err := s.chatMessages.GetOne(ctx, domain.GetChatMessageInput{ChatMessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	if msg.SenderID != auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrInvalidUpdOrDelMsgAttempt
	}

	if err := s.chatMessages.Update(ctx, domain.UpdateChatMessageInput{
		ChatMessageID: input.MessageID,
		Content:       input.Text,
	}); err != nil {
		return nil, err
	}

	msg, err = s.chatMessages.GetOne(ctx, domain.GetChatMessageInput{ChatMessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	s.hub.BroadcastMessageUpdated(msg.ChatID, msg)

	return &UpdateChatMessageResponse{Message: msg}, nil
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

	s.hub.BroadcastMessageDeleted(msg.ChatID, msg.ID)

	return s.chatMessages.Delete(ctx, domain.DeleteChatMessageInput{ChatMessageID: input.MessageID})
}
