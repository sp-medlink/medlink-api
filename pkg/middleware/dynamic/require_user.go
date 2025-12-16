package dynamic

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/internal/user/auth"
)

func RequireUserMiddleware() endpoint.Middleware {
	return func(next endpoint.Endpoint) endpoint.Endpoint {
		return func(ctx context.Context, request interface{}) (response interface{}, err error) {
			if auth.GetCurrentUser(ctx) == nil {
				return nil, herodot.ErrUnauthorized
			}

			return next(ctx, request)
		}
	}
}

func WSRequireUserMiddleware(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if auth.GetCurrentUser(r.Context()) == nil {
			w.WriteHeader(http.StatusUnauthorized)
			return
		}

		next.ServeHTTP(w, r)
	})
}
