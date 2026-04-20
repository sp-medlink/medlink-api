package mynotifications

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/me/notifications USER.MyNotifications listMyNotifications
//
// # List my notifications, newest first.
//
// Responses:
//
//	200: listMyNotificationsResponse
func listHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeList, kithttp.EncodeJSONResponse, options...)
}

// swagger:route GET /user/me/notifications/unread-count USER.MyNotifications getMyUnreadCount
//
// # Unread notification count for the current user
//
// Responses:
//
//	200: unreadCountResponse
func unreadCountHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, kithelper.EmptyRequest, kithttp.EncodeJSONResponse, options...)
}

// swagger:route POST /user/me/notifications/{id}/read USER.MyNotifications markMyNotificationRead
//
// # Mark a single notification as read
//
// Responses:
//
//	200:
func markReadHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeMarkRead, kithelper.EmptyResponse, options...)
}

// swagger:route POST /user/me/notifications/read-all USER.MyNotifications markAllMyNotificationsRead
//
// # Mark all my notifications as read
//
// Responses:
//
//	200:
func markAllReadHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, kithelper.EmptyRequest, kithelper.EmptyResponse, options...)
}

func RegisterHTTPHandlers(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(listHandler(eps.list, options...))
	router.Methods(http.MethodGet).Path("/unread-count").Handler(unreadCountHandler(eps.unreadCount, options...))
	router.Methods(http.MethodPost).Path("/read-all").Handler(markAllReadHandler(eps.markAllRead, options...))
	router.Methods(http.MethodPost).Path("/{id}/read").Handler(markReadHandler(eps.markRead, options...))
}

func decodeList(_ context.Context, r *http.Request) (interface{}, error) {
	input := ListInput{}
	q := r.URL.Query()
	if v := q.Get("limit"); v != "" {
		n, err := strconv.Atoi(v)
		if err != nil {
			return nil, herodot.ErrBadRequest.WithReason("Invalid limit")
		}
		input.Limit = n
	}
	if v := q.Get("unread_only"); v == "true" || v == "1" {
		input.UnreadOnly = true
	}
	return input, nil
}

func decodeMarkRead(_ context.Context, r *http.Request) (interface{}, error) {
	id, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (id)")
	}
	if _, err := uuid.Parse(id); err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}
	return MarkReadInput{NotificationID: id}, nil
}
