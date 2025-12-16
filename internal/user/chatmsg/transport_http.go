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

func sendChatMessageHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSendChatMessage,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func getManyChatMessagesHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyChatMessages,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func updateChatMessageHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateChatMessage,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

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
	router.Methods(http.MethodPut).Path("/{id}").Handler(updateChatMessageHandler(endpoints.updateChatMessage, options...))
	router.Methods(http.MethodDelete).Path("/{id}").Handler(deleteChatMessageHandler(endpoints.deleteChatMessage, options...))
}

func decodeSendChatMessage(_ context.Context, r *http.Request) (interface{}, error) {
	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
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
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyChatMessagesInput{ChatID: chatId}, nil
}

func decodeUpdateChatMessage(_ context.Context, r *http.Request) (interface{}, error) {
	msgId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(msgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateChatMessageInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.MessageID = msgId

	return input, nil
}

func decodeDeleteChatMessage(_ context.Context, r *http.Request) (interface{}, error) {
	msgId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(msgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteChatMessageInput{MessageID: msgId}, nil
}
