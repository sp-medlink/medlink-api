package chatmsg

import (
	"sync"

	"github.com/gorilla/websocket"
	"github.com/sp-medlink/medlink-api/internal/user/chatmsg/domain"
)

// swagger:response chatWSUpdate
type eventWrapper struct {
	// in: body
	Body ChatWSUpdate
}

// swagger:model
type ChatWSUpdate struct {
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

func (h *Hub) BroadcastMessageCreated(chatID string, resp *SendChatMessageResponse) {
	h.Broadcast(chatID, &ChatWSUpdate{
		Type:    "message.created",
		Payload: resp,
	})
}

func (h *Hub) BroadcastMessageUpdated(chatID string, msg *domain.ChatMessage) {
	h.Broadcast(chatID, &ChatWSUpdate{
		Type:    "message.updated",
		Payload: msg,
	})
}

func (h *Hub) BroadcastMessageDeleted(chatID string, msgId string) {
	h.Broadcast(chatID, &ChatWSUpdate{
		Type: "message.deleted",
		Payload: &struct {
			ID string `json:"id"`
		}{
			ID: msgId,
		},
	})
}

func (h *Hub) Broadcast(chatID string, event *ChatWSUpdate) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for conn := range h.chats[chatID] {
		_ = conn.WriteJSON(event)
	}
}
