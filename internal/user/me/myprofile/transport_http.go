package myprofile

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/me USER.MyProfile getProfile
//
// # Get info on my user profile
//
// Responses:
//
//	200: getProfileResponseForUser
func getProfileHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PUT /user/me USER.MyProfile updateProfile
//
// # Update my user profile
//
// Responses:
//
//	200:
func updateProfileHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateProfile,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route DELETE /user/me USER.MyProfile deleteProfile
//
// # Delete my user profile
//
// Responses:
//
//	200:
func deleteProfileHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/me").Handler(getProfileHandler(endpoints.getProfile, options...))
	router.Methods(http.MethodPut).Path("/me").Handler(updateProfileHandler(endpoints.updateProfile, options...))
	router.Methods(http.MethodDelete).Path("/me").Handler(deleteProfileHandler(endpoints.deleteProfile, options...))
}

func decodeUpdateProfile(_ context.Context, r *http.Request) (interface{}, error) {
	var input UpdateProfileInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}
