package users

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/doctor/users/{user_id} DOCTORS.Users getUser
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{user_id}").Handler(getUserHandler(endpoints.getUser, options...))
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
