package chatmsg

import (
	"net/http"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
)

func RegisterWebsockets(router *mux.Router, hub *Hub, middlewareChain func(http.Handler) http.Handler) {
	router.Path("/{chat_id}").Handler(middlewareChain(ChatWSHandler(hub)))
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // replace with proper origin check later
	},
}

func ChatWSHandler(hub *Hub) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chatId, ok := mux.Vars(r)["chat_id"]
		if !ok {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		_, err := uuid.Parse(chatId)
		if err != nil {
			w.WriteHeader(http.StatusBadRequest)
			return
		}

		conn, err := upgrader.Upgrade(w, r, nil)
		if err != nil {
			return
		}

		hub.Add(chatId, conn)
		defer func() {
			hub.Remove(chatId, conn)
			conn.Close()
		}()

		// We do NOT read messages here
		// Messages come via REST
		for {
			if _, _, err := conn.ReadMessage(); err != nil {
				break
			}
		}
	}
}
