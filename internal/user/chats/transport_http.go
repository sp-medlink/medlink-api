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

func createChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateChat,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func getManyChatsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func getChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetChat,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func deleteChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteChat,
		kithelper.EmptyResponse,
		options...,
	)
}

func sendChatMessageHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSendChatMessage,
		kithelper.EmptyResponse,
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
		kithelper.EmptyResponse,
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
	router.Methods(http.MethodPost).Path("").Handler(createChatHandler(endpoints.createChat, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyChatsHandler(endpoints.getManyChats, options...))
	router.Methods(http.MethodGet).Path("/{chat_id}").Handler(getChatHandler(endpoints.getChat, options...))
	router.Methods(http.MethodDelete).Path("/{chat_id}").Handler(deleteChatHandler(endpoints.deleteChat, options...))
	router.Methods(http.MethodPost).Path("/{chat_id}/messages").Handler(sendChatMessageHandler(endpoints.sendChatMessage, options...))
	router.Methods(http.MethodGet).Path("/{chat_id}/messages").Handler(getManyChatMessagesHandler(endpoints.getManyChatMessages, options...))
	router.Methods(http.MethodPut).Path("/{chat_id}/messages/{id}").Handler(updateChatMessageHandler(endpoints.updateChatMessage, options...))
	router.Methods(http.MethodDelete).Path("/{chat_id}/messages/{id}").Handler(deleteChatMessageHandler(endpoints.deleteChatMessage, options...))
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
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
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
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteChatInput{ChatID: chatId}, nil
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
