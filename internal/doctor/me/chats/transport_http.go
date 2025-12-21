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

// swagger:route GET /user/doctor/departments/{doc_dept_id}/chats DOCTOR.MyDepartments.Chats getManyChats
//
// # Get all my existing chats
//
// Responses:
//
//	200: getManyChatsResponseForDoctor
func getManyChatsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyChats,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/departments/{doc_dept_id}/chats/{chat_id} DOCTOR.MyDepartments.Chats getChat
//
// # Get info on one of my existing chats
//
// Responses:
//
//	200: getChatResponseForDoctor
func getChatHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetChat,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/doctor/departments/{doc_dept_id}/chats/{chat_id} DOCTOR.MyDepartments.Chats deleteChat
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
	//router.Methods(http.MethodPost).Path("").Handler(createChatHandler(endpoints.createChat, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyChatsHandler(endpoints.getManyChats, options...))
	router.Methods(http.MethodGet).Path("/{chat_id}").Handler(getChatHandler(endpoints.getChat, options...))
	router.Methods(http.MethodDelete).Path("/{chat_id}").Handler(deleteChatHandler(endpoints.deleteChat, options...))
}

func decodeCreateChat(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateChatInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId

	return input, nil
}

func decodeGetChat(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err = uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetChatInput{
		DoctorDepartmentID: docDeptId,
		ChatID:             chatId,
	}, nil
}

func decodeGetManyChats(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyChatsInput{DoctorDepartmentID: docDeptId}, nil
}

func decodeDeleteChat(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	chatId, ok := mux.Vars(r)["chat_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (chat_id)")
	}

	_, err = uuid.Parse(chatId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteChatInput{
		DoctorDepartmentID: docDeptId,
		ChatID:             chatId,
	}, nil
}
