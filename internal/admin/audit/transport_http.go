package audit

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
)

// swagger:route GET /user/admin/audit ADMIN.Audit getManyAuditLogs
//
// # Read the audit log (platform-admin only).
// Query params: limit (default 100, max 500), action, actor_id.
//
// Responses:
//
//	200: getManyAuditLogsResponse
func getManyAuditLogsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyAuditLogs,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getManyAuditLogsHandler(eps.getManyAuditLogs, options...))
}

func decodeGetManyAuditLogs(_ context.Context, r *http.Request) (interface{}, error) {
	q := r.URL.Query()
	limit := 0
	if s := q.Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			limit = n
		}
	}
	return GetManyAuditLogsInput{
		Limit:   limit,
		Action:  q.Get("action"),
		ActorID: q.Get("actor_id"),
	}, nil
}
