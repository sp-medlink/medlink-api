package chatmsg

import (
	"context"
	"time"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgxpool"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/adapters"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
	"github.com/sp-medlink/medlink-api/internal/user/repository/chats"
	"github.com/sp-medlink/medlink-api/pkg/pgxhelper"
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
	pg                 *pgxpool.Pool
	hub                *Hub
	chatMessages       domain.ChatMessagesRepository
	chats              domain.ChatsRepository
	messageAttachments domain.AttachmentsRepository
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
		d.chatMessages = adapters.NewChatMessagesRepositoryPg(pg)
		d.chats = adapters.NewChatsRepositoryPg(pg)
		d.messageAttachments = adapters.NewAttachmentsRepositoryPg(pg)
	}
}

func WithWebsockets(hub *Hub) option {
	return func(d *service) {
		d.hub = hub
	}
}

type GetChatInput struct {
	ChatID string `json:"chat_id"`
}

func (s *service) GetChat(ctx context.Context, input GetChatInput) (*domain.Chat, error) {
	chat, err := s.chats.GetOne(ctx, domain.GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	if chat.UserID != auth.GetCurrentUser(ctx).ID && chat.DoctorUserID != auth.GetCurrentUser(ctx).ID {
		return nil, chats.ErrChatNotFound
	}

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
		return nil, domain.ErrChatMsgNotFound
	}
	if msg.SenderUserID != auth.GetCurrentUser(ctx).ID {
		return nil, domain.ErrInvalidUpdOrDelMsgAttempt
	}

	return msg, nil
}

// swagger:model
type ChatMessageWithAttachments struct {
	ID           string                      `json:"id"`
	ChatID       string                      `json:"chat_id"`
	SenderUserID string                      `json:"sender_user_id"`
	TextContent  string                      `json:"text_content"`
	Attachments  []*domain.MessageAttachment `json:"attachments"`
	CreatedAt    time.Time                   `json:"created_at"`
	UpdatedAt    time.Time                   `json:"updated_at"`
}

func mapDBMsgToMsgWithAttachs(msg *domain.ChatMessage, attachments []*domain.MessageAttachment) *ChatMessageWithAttachments {
	return &ChatMessageWithAttachments{
		ID:           msg.ID,
		ChatID:       msg.ChatID,
		SenderUserID: msg.SenderUserID,
		TextContent:  msg.TextContent,
		Attachments:  attachments,
		CreatedAt:    msg.CreatedAt,
		UpdatedAt:    msg.UpdatedAt,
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
	_, err := s.GetChat(ctx, GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	if input.TextContent == "" && (input.AttachmentUrls == nil || len(input.AttachmentUrls) == 0) {
		return nil, domain.ErrEmptyMsgAttempt
	}

	var messageId string

	if err := pgxhelper.InTransaction(ctx, s.pg, func(ctx context.Context, tx pgx.Tx) error {
		msgId, err := s.chatMessages.Create(ctx, tx, domain.CreateChatMessageInput{
			ChatID:      input.ChatID,
			SenderID:    auth.GetCurrentUser(ctx).ID,
			TextContent: input.TextContent,
		})
		if err != nil {
			return err
		}

		messageId = msgId

		if input.AttachmentUrls != nil && len(input.AttachmentUrls) > 0 {
			if err := s.messageAttachments.Create(ctx, tx, domain.CreateMessageAttachmentInput{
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

	attachs, err := s.messageAttachments.GetMany(ctx, domain.GetManyMessageAttachmentsInput{MessageID: messageId})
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
	_, err := s.GetChat(ctx, GetChatInput{ChatID: input.ChatID})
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

	var mappedMsgs []*ChatMessageWithAttachments
	for _, msg := range msgs {
		attachs, err := s.messageAttachments.GetMany(ctx, domain.GetManyMessageAttachmentsInput{MessageID: msg.ID})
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
	Message *domain.ChatMessage `json:"message"`
}

func (s *service) UpdateChatMessage(ctx context.Context, input UpdateChatMessageInput) (*UpdateChatMessageResponse, error) {
	_, err := s.GetChat(ctx, GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return nil, err
	}

	_, err = s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return nil, err
	}

	if input.TextContent == "" {
		return nil, domain.ErrEmptyMsgAttempt
	}

	if err := s.chatMessages.Update(ctx, domain.UpdateChatMessageInput{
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
	_, err := s.GetChat(ctx, GetChatInput{ChatID: input.ChatID})
	if err != nil {
		return err
	}

	_, err = s.getChatMessage(ctx, getChatMessageInput{ChatID: input.ChatID, MessageID: input.MessageID})
	if err != nil {
		return err
	}

	s.hub.BroadcastMessageDeleted(input.ChatID, input.MessageID)

	return s.chatMessages.Delete(ctx, domain.DeleteChatMessageInput{ChatMessageID: input.MessageID})
}
