package chatmsg

import (
	"sync"

	"github.com/gorilla/websocket"
	"github.com/sp-medlink/medlink-api/internal/user/chatmsg/domain"
)

type Event struct {
	Type    string
	Payload any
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

func (h *Hub) BroadcastMessageCreated(chatID string, msg *domain.ChatMessage) {
	h.Broadcast(chatID, &Event{
		Type:    "message_created",
		Payload: msg,
	})
}

func (h *Hub) BroadcastMessageUpdated(chatID string, msg *domain.ChatMessage) {
	h.Broadcast(chatID, &Event{
		Type:    "message_updated",
		Payload: msg,
	})
}

func (h *Hub) BroadcastMessageDeleted(chatID string, msgId string) {
	var resp struct {
		MessageID string `json:"message_id"`
	}

	resp.MessageID = msgId

	h.Broadcast(chatID, &Event{
		Type:    "message_deleted",
		Payload: &resp,
	})
}

func (h *Hub) Broadcast(chatID string, event *Event) {
	h.mu.RLock()
	defer h.mu.RUnlock()

	for conn := range h.chats[chatID] {
		_ = conn.WriteJSON(event)
	}
}
