package chatmsg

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

// swagger:route POST /user/me/chats/{chat_id}/messages USER.MyChats.Messaging sendChatMessage
//
// # Send a message in a chat
//
// Responses:
//
//	200: sendChatMessageResponse
func sendChatMessageHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSendChatMessage,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/me/chats/{chat_id}/messages USER.MyChats.Messaging getManyChatMessages
//
// # Get all messages in a chat
//
// Responses:
//
//	200: getManyChatMessagesResponse
func getManyChatMessagesHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyChatMessages,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PUT /user/me/chats/{chat_id}/messages/{msg_id} USER.MyChats.Messaging updateChatMessage
//
// # Update a message in a chat
//
// Responses:
//
//	200: updateChatMessageResponse
func updateChatMessageHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateChatMessage,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/me/chats/{chat_id}/messages/{msg_id} USER.MyChats.Messaging deleteChatMessage
//
// # Delete a message in a chat
//
// Responses:
//
//	200:
func deleteChatMessageHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteChatMessage,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(sendChatMessageHandler(endpoints.sendChatMessage, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyChatMessagesHandler(endpoints.getManyChatMessages, options...))
	router.Methods(http.MethodPut).Path("/{msg_id}").Handler(updateChatMessageHandler(endpoints.updateChatMessage, options...))
	router.Methods(http.MethodDelete).Path("/{msg_id}").Handler(deleteChatMessageHandler(endpoints.deleteChatMessage, options...))
}

func decodeSendChatMessage(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SendChatMessageInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.ChatID = chatId

	return input, nil
}

func decodeGetManyChatMessages(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyChatMessagesInput{ChatID: chatId}, nil
}

func decodeUpdateChatMessage(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	msgId, ok := mux.Vars(r)["msg_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (msg_id)")
	}

	_, err = uuid.Parse(msgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateChatMessageInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.ChatID = chatId
	input.MessageID = msgId

	return input, nil
}

func decodeDeleteChatMessage(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	msgId, ok := mux.Vars(r)["msg_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (msg_id)")
	}

	_, err = uuid.Parse(msgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteChatMessageInput{ChatID: chatId, MessageID: msgId}, nil
}
