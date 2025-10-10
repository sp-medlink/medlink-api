package auth

import (
	"context"
	"errors"
	"log/slog"
	"net/http"
	"strings"

	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
	"github.com/sp-medlink/medlink-api/pkg/middleware/dynamic"
)

type middleware struct {
	service Service
	logger  *slog.Logger
}

func NewMiddleware(s Service, logger *slog.Logger) *middleware {
	return &middleware{
		service: s,
		logger:  logger,
	}
}

func (m *middleware) Authenticate(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		headerVal := r.Header.Get("Authorization")
		if headerVal == "" || !strings.HasPrefix(headerVal, "Bearer ") {
			next.ServeHTTP(w, r)
			return
		}

		c := herodot.StatusCodeCarrier(nil)

		token := strings.TrimPrefix(headerVal, "Bearer ")
		resp, err := m.service.Authenticate(r.Context(), AuthenticateInput{Token: token})
		if errors.As(err, &c) {
			kithelper.WriteErrorCode(w, c.StatusCode(), err)
			return
		} else if err != nil {
			kithelper.WriteErrorInternalServer(m.logger, w, err)
			return
		}

		ctx := context.WithValue(r.Context(), dynamic.ContextKeyUser, resp.User)
		next.ServeHTTP(w, r.WithContext(ctx))
	})
}
