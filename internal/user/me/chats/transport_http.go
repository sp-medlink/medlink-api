package chats

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route POST /user/me/chats USER.MyChats createChat
//
// # Create a chat with a doctor
//
// Responses:
//
//	200: createChatResponse
func createChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateChat,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/me/chats USER.MyChats getManyChats
//
// # Get all my existing chats
//
// Responses:
//
//	200: getManyChatsResponseForUser
func getManyChatsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/me/chats/{chat_id} USER.MyChats getChat
//
// # Get info on one of my existing chats
//
// Responses:
//
//	200: getChatResponseForUser
func getChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetChat,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/me/chats/{chat_id} USER.MyChats deleteChat
//
// # Delete one of my existing chats
//
// Responses:
//
//	200:
func deleteChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteChat,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createChatHandler(endpoints.createChat, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyChatsHandler(endpoints.getManyChats, options...))
	router.Methods(http.MethodGet).Path("/{chat_id}").Handler(getChatHandler(endpoints.getChat, options...))
	router.Methods(http.MethodDelete).Path("/{chat_id}").Handler(deleteChatHandler(endpoints.deleteChat, options...))
}

func decodeCreateChat(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateChatInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeGetChat(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetChatInput{ChatID: chatId}, nil
}

func decodeDeleteChat(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteChatInput{ChatID: chatId}, nil
}
