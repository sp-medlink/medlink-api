package chatmsg

import (
	"sync"

	"github.com/gorilla/websocket"
	"github.com/sp-medlink/medlink-api/internal/user/me/chatmsg/domain"
)

// swagger:response eventMessage
type eventWrapper struct {
	// in: body
	Body EventMessage
}

// swagger:model
type EventMessage struct {
	Type    string `json:"type"`
	Payload any    `json:"payload"`
}

type Hub struct {
	mu    sync.RWMutex
	chats map[string]map[*websocket.Conn]struct{}
}

func NewHub() *Hub {
	return &Hub{
		chats: make(map[string]map[*websocket.Conn]struct{}),
	}
}

func (h *Hub) Add(chatID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	if h.chats[chatID] == nil {
		h.chats[chatID] = make(map[*websocket.Conn]struct{})
	}
	h.chats[chatID][conn] = struct{}{}
}

func (h *Hub) Remove(chatID string, conn *websocket.Conn) {
	h.mu.Lock()
	defer h.mu.Unlock()

	delete(h.chats[chatID], conn)
	if len(h.chats[chatID]) == 0 {
		delete(h.chats, chatID)
	}
}

func (h *Hub) BroadcastMessageCreated(chatID string, msg *ChatMessageWithAttachments) {
	h.Broadcast(chatID, &EventMessage{
		Type:    "message.created",
		Payload: msg,
	})
}

func (h *Hub) BroadcastMessageUpdated(chatID string, msg *domain.ChatMessage) {
	h.Broadcast(chatID, &EventMessage{
		Type:    "message.updated",
		Payload: msg,
	})
}

type BroadcastMessageDeletedPayload struct {
	ID string `json:"id"`
}

func (h *Hub) BroadcastMessageDeleted(chatID string, msgId string) {
	h.Broadcast(chatID, &EventMessage{
		Type: "message.deleted",
		Payload: &BroadcastMessageDeletedPayload{
			ID: msgId,
		},
	})
}

func (h *Hub) Broadcast(chatID string, event *EventMessage) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for conn := range h.chats[chatID] {
		_ = conn.WriteJSON(event)
	}
}
