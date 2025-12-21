package users

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/doctor/users/{user_id} DOCTOR.Users getUserForDoctor
//
// # Get info on a user (patient)
//
// Responses:
//
//	200: getUserResponseForDoctor
func getUserHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetUser,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/users DOCTOR.Users getManyUsersForDoctor
//
// # Get all users (patients) on the platform
//
// Responses:
//
//	200: getManyUsersResponseForDoctor
func getManyUsersResponseHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{user_id}").Handler(getUserHandler(endpoints.getUser, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyUsersResponseHandler(endpoints.getManyUsers, options...))
}

func decodeGetUser(_ context.Context, r *http.Request) (interface{}, error) {
	userId, ok := mux.Vars(r)["user_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (user_id)")
	}

	_, err := uuid.Parse(userId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetUserInput{
		UserID: userId,
	}, nil
}
