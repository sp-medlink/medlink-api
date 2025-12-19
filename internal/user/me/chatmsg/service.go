package chatmsg

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	adapters2 "github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/adapters"
	domain2 "github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
)

type Service interface {
	SendChatMessage(ctx context.Context, input SendChatMessageInput) (*SendChatMessageResponse, error)
	GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error)
	UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) (*UpdateChatMessageResponse, error)
	DeleteChatMessage(ctx context.Context, input DeleteChatMessageInput) error
}

type ChatService interface {
	GetChat(ctx context.Context, input GetChatInput) (*domain2.Chat, error)
}

type service struct {
	pg                 *pgxpool.Pool
	hub                *Hub
	chatMessages       domain2.ChatMessagesRepository
	chats              domain2.ChatsRepository
	messageAttachments domain2.AttachmentsRepository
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
		d.chatMessages = adapters2.NewChatMessagesRepositoryPg(pg)
		d.chats = adapters2.NewChatsRepositoryPg(pg)
		d.messageAttachments = adapters2.NewAttachmentsRepositoryPg(pg)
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

func (s *service) GetChat(ctx context.Context, input GetChatInput) (*domain2.Chat, error) {
	chat, err := s.chats.GetOne(ctx, domain2.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	if chat.UserID != input.UserID && chat.DoctorUserID != input.UserID {
		return nil, domain2.ErrChatNotFound
	}

	return chat, nil
}

type getChatMessageInput struct {
	ChatID    string `json:"chat_id"`
	MessageID string `json:"message_id"`
}

func (s *service) getChatMessage(ctx context.Context, input getChatMessageInput) (*domain2.ChatMessage, error) {
	msg, err := s.chatMessages.GetOne(ctx, domain2.GetChatMessageInput{ChatMessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	if msg.ChatID != input.ChatID {
		return nil, domain2.ErrChatMsgNotFound
	}
	if msg.SenderID != auth.GetCurrentUser(ctx).ID {
		return nil, domain2.ErrInvalidUpdOrDelMsgAttempt
	}

	return msg, nil
}

// swagger:model
type ChatMessageWithAttachments struct {
	ID          string                       `json:"id"`
	ChatID      string                       `json:"chat_id"`
	SenderID    string                       `json:"sender_id"`
	TextContent string                       `json:"text_content"`
	Attachments []*domain2.MessageAttachment `json:"attachments"`
	CreatedAt   time.Time                    `json:"created_at"`
	UpdatedAt   time.Time                    `json:"updated_at"`
}

func mapDBMsgToMsgWithAttachs(msg *domain2.ChatMessage, attachments []*domain2.MessageAttachment) *ChatMessageWithAttachments {
	return &ChatMessageWithAttachments{
		ID:          msg.ID,
		ChatID:      msg.ChatID,
		SenderID:    msg.SenderID,
		TextContent: msg.TextContent,
		Attachments: attachments,
		CreatedAt:   msg.CreatedAt,
		UpdatedAt:   msg.UpdatedAt,
	}
}

// swagger:parameters sendChatMessage
type sendChatMessageParamsWrapper struct {
	// in: body
	// required: true
	Body SendChatMessageParams
}

// swagger:model
type SendChatMessageParams struct {
	TextContent    string   `json:"text_content"`
	AttachmentUrls []string `json:"attachment_urls"`
}

type SendChatMessageInput struct {
	ChatID         string   `json:"chat_id"`
	TextContent    string   `json:"text_content"`
	AttachmentUrls []string `json:"attachment_urls"`
}

// swagger:response sendChatMessageResponse
type sendChatMessageResponseWrapper struct {
	// in: body
	Body SendChatMessageResponse
}

// swagger:model
type SendChatMessageResponse struct {
	Message *ChatMessageWithAttachments `json:"message"`
}

func (s *service) SendChatMessage(ctx context.Context, input SendChatMessageInput) (*SendChatMessageResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	var messageId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		msgId, err := s.chatMessages.Create(ctx, tx, domain2.CreateChatMessageInput{
			ChatID:      input.ChatID,
			SenderID:    auth.GetCurrentUser(ctx).ID,
			TextContent: input.TextContent,
		})
		if err != nil {
			return err
		}

		messageId = msgId

		if input.AttachmentUrls != nil && len(input.AttachmentUrls) > 0 {
			if err := s.messageAttachments.Create(ctx, tx, domain2.CreateMessageAttachmentInput{
				MessageID: msgId,
				FilePaths: input.AttachmentUrls,
			}); err != nil {
				return err
			}
		}

		return nil
	}); err != nil {
		return nil, err
	}

	msg, err := s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: messageId})
	if err != nil {
		return nil, err
	}

	attachs, err := s.messageAttachments.GetMany(ctx, domain2.GetManyMessageAttachmentsInput{MessageID: messageId})
	if err != nil {
		return nil, err
	}

	mappedMsg := mapDBMsgToMsgWithAttachs(msg, attachs)

	s.hub.BroadcastMessageCreated(input.ChatID, mappedMsg)

	return &SendChatMessageResponse{Message: mappedMsg}, nil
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
	Messages []*ChatMessageWithAttachments `json:"messages"`
}

func (s *service) GetManyChatMessages(ctx context.Context, input GetManyChatMessagesInput) (*GetManyChatMessagesResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	msgs, err := s.chatMessages.GetMany(ctx, domain2.GetManyChatMessagesInput{
		ChatID:  input.ChatID,
		OrderBy: "cm.created_at DESC",
	})
	if err != nil {
		return nil, err
	}

	var mappedMsgs []*ChatMessageWithAttachments
	for _, msg := range msgs {
		attachs, err := s.messageAttachments.GetMany(ctx, domain2.GetManyMessageAttachmentsInput{MessageID: msg.ID})
		if err != nil {
			return nil, err
		}

		mappedMsgs = append(mappedMsgs, mapDBMsgToMsgWithAttachs(msg, attachs))
	}

	return &GetManyChatMessagesResponse{Messages: mappedMsgs}, nil
}

// swagger:parameters updateChatMessage
type updateChatMessageParamsWrapper struct {
	// in: body
	// required: true
	Body UpdateChatMessageParams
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
	Message *domain2.ChatMessage `json:"message"`
}

func (s *service) UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) (*UpdateChatMessageResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{UserID: auth.GetCurrentUser(ctx).ID, ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	_, err = s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	if err := s.chatMessages.Update(ctx, domain2.UpdateChatMessageInput{
		ChatMessageID: input.MessageID,
		TextContent:   input.TextContent,
	}); err != nil {
		return nil, err
	}

	msg, err := s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	s.hub.BroadcastMessageUpdated(input.ChatID, msg)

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

	_, err = s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return err
	}

	s.hub.BroadcastMessageDeleted(input.ChatID, input.MessageID)

	return s.chatMessages.Delete(ctx, domain2.DeleteChatMessageInput{ChatMessageID: input.MessageID})
}
