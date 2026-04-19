package standard

import (
	"context"
	"errors"
	"net/http"
	"strings"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// extractToken resolves the bearer token for a request.
//
// REST clients must send `Authorization: Bearer …`. WebSocket upgrades
// are a special case: browsers can't set custom headers on the WebSocket
// constructor, so the only transports available to a browser are
// cookies, the Sec-WebSocket-Protocol subprotocol, or a query param.
// We accept `?token=` **only on upgrade requests** so REST access logs
// never see tokens in URLs. iOS / native clients still use the header.
func extractToken(r *http.Request) string {
	if h := r.Header.Get("Authorization"); strings.HasPrefix(h, "Bearer ") {
		return strings.TrimPrefix(h, "Bearer ")
	}
	if isWebSocketUpgrade(r) {
		return r.URL.Query().Get("token")
	}
	return ""
}

func isWebSocketUpgrade(r *http.Request) bool {
	return strings.Contains(
		strings.ToLower(r.Header.Get("Connection")), "upgrade",
	) && strings.EqualFold(r.Header.Get("Upgrade"), "websocket")
}

func (m *middleware) RequestAuthenticator(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		token := extractToken(r)
		if token == "" {
			next.ServeHTTP(w, r)
			return
		}

		c := herodot.StatusCodeCarrier(nil)

		resp, err := m.service.AuthenticateRequest(r.Context(), auth.AuthenticateInput{Token: token})
		if errors.As(err, &c) {
			kithelper.WriteErrorCode(w, c.StatusCode(), err)
			return
		} else if err != nil {
			kithelper.WriteErrorInternalServer(m.logger, w, err)
			return
		}

		ctx := context.WithValue(r.Context(), auth.ContextKeyUser, resp.User)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
