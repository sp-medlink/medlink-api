package chatmsg

import (
	"errors"
	"log/slog"
	"net/http"
	"runtime/debug"

	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/gorilla/websocket"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

func RegisterWebsockets(router *mux.Router, hub *Hub, s ChatService, logger *slog.Logger, middlewareChain func(http.Handler) http.Handler) {
	router.Path("/{chat_id}").Handler(middlewareChain(ChatWSHandler(hub, s, logger)))
}

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true // replace with proper origin check later
	},
}

func ChatWSHandler(hub *Hub, s ChatService, logger *slog.Logger) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		chatId, ok := mux.Vars(r)["chat_id"]
		if !ok {
			http.Error(w, "Invalid request path parameter", http.StatusBadRequest)
			return
		}

		_, err := uuid.Parse(chatId)
		if err != nil {
			http.Error(w, err.Error(), http.StatusBadRequest)
			return
		}

		_, err = s.GetChat(r.Context(), GetChatInput{UserID: auth.GetCurrentUser(r.Context()).ID, ChatID: chatId})
		if err != nil {
			var sc herodot.StatusCodeCarrier
			var rc herodot.ReasonCarrier

			if errors.As(err, &sc) {
				reason := http.StatusText(sc.StatusCode())

				if errors.As(err, &rc) {
					reason = rc.Reason()
				}

				http.Error(w, reason, sc.StatusCode())
				return
			}

			logger.Error("INTERNAL SERVER ERROR",
				"error", err.Error(),
				"stack", string(debug.Stack()),
			)
			http.Error(w, err.Error(), http.StatusInternalServerError)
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
