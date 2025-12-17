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

type ChatService interface {
	GetChat(ctx context.Context, input GetChatInput) (*domain.Chat, error)
}

type service struct {
	hub          *Hub
	chatMessages domain.ChatMessagesRepository
	chats        domain.ChatsRepository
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
		d.chats = adapters.NewChatsRepositoryPg(pg)
	}
}

func WithWebsockets(hub *Hub) option {
	return func(d *service) {
		d.hub = hub
	}
}

type GetChatInput struct {
	UserID string `json:"user_id"`
	ChatID string `json:"chat_id"`
}

func (s *service) GetChat(ctx context.Context, input GetChatInput) (*domain.Chat, error) {
	chat, err := s.chats.GetOne(ctx, domain.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	// TODO: check whether user belongs to chat
	/*
		if chat.UserID != input.UserID {
			return nil, domain.ErrChatNotFound
		}
	*/

	return chat, nil
}

type getChatMessageInput struct {
	ChatID    string `json:"chat_id"`
	MessageID string `json:"message_id"`
}

func (s *service) getChatMessage(ctx context.Context, input getChatMessageInput) (*domain.ChatMessage, error) {
	msg, err := s.chatMessages.GetOne(ctx, domain.GetChatMessageInput{ChatMessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	if msg.ChatID != input.ChatID {
		return nil, domain.ErrChatMessageNotFound
	}

	if msg.SenderID != auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrInvalidUpdOrDelMsgAttempt
	}

	return msg, nil
}

// swagger:parameters sendChatMessage
type sendChatMessageParamsWrapper struct {
	// in: body
	// required: true
	Body SendChatMessageParams
}

// swagger:model
type SendChatMessageParams struct {
	TextContent string `json:"text_content"`
}

type SendChatMessageInput struct {
	ChatID      string `json:"chat_id"`
	TextContent string `json:"text_content"`
}

// swagger:response sendChatMessageResponse
type sendChatMessageResponseWrapper struct {
	// in: body
	Body SendChatMessageResponse
}

// swagger:model
type SendChatMessageResponse struct {
	Message *domain.ChatMessage `json:"message"`
}

func (s *service) SendChatMessage(ctx context.Context, input SendChatMessageInput) (*SendChatMessageResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	msgId, err := s.chatMessages.Create(ctx, domain.CreateChatMessageInput{
		ChatID:      input.ChatID,
		SenderID:    auth.GetCurrentUser(ctx).ID,
		TextContent: input.TextContent,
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

type GetManyChatMessagesInput struct {
	ChatID string `json:"chat_id"`
}

// swagger:response getManyChatMessagesResponse
type getManyChatMessagesResponseWrapper struct {
	// in: body
	Body GetManyChatMessagesResponse
}

// swagger:model
type GetManyChatMessagesResponse struct {
	Messages []*domain.ChatMessage `json:"messages"`
}

func (s *service) GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	msgs, err := s.chatMessages.GetMany(ctx, domain.GetManyChatMessagesInput{
		ChatID:  input.ChatID,
		OrderBy: "cm.created_at DESC",
	})
	if err != nil {
		return nil, err
	}

	return &GetManyChatMessagesResponse{Messages: msgs}, nil
}

// swagger:parameters updateChatMessage
type updateChatMessageParamsWrapper struct {
	// in: body
	// required: true
	Body SendChatMessageParams
}

// swagger:model
type UpdateChatMessageParams struct {
	TextContent string `json:"text_content"`
}

type UpdateChatMessageInput struct {
	ChatID      string `json:"chat_id"`
	MessageID   string `json:"message_id"`
	TextContent string `json:"text_content"`
}

// swagger:response updateChatMessageResponse
type updateChatMessageResponseWrapper struct {
	// in: body
	Body UpdateChatMessageResponse
}

// swagger:model
type UpdateChatMessageResponse struct {
	Message *domain.ChatMessage `json:"message"`
}

func (s *service) UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) (*UpdateChatMessageResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	msg, err := s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	if err := s.chatMessages.Update(ctx, domain.UpdateChatMessageInput{
		ChatMessageID: input.MessageID,
		TextContent:   input.TextContent,
	}); err != nil {
		return nil, err
	}

	msg, err = s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	s.hub.BroadcastMessageUpdated(msg.ChatID, msg)

	return &UpdateChatMessageResponse{Message: msg}, nil
}

type DeleteChatMessageInput struct {
	ChatID    string `json:"chat_id"`
	MessageID string `json:"message_id"`
}

func (s *service) DeleteChatMessage(ctx context.Context, input DeleteChatMessageInput) error {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return err
	}

	msg, err := s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return err
	}

	s.hub.BroadcastMessageDeleted(msg.ChatID, msg.ID)

	return s.chatMessages.Delete(ctx, domain.DeleteChatMessageInput{ChatMessageID: input.MessageID})
}
