package mydocprofile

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

// swagger:route POST /user/doctor DOCTORS.Profile createProfile
//
// # Create a doctor profile for myself
//
// Responses:
//
//	200:
func createProfileHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateProfile,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/doctor DOCTORS.Profile getProfile
//
// # Get my doctor profile
//
// Responses:
//
//	200: getProfileResponseForDoctor
func getProfileHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createProfileHandler(endpoints.createProfile, options...))
	router.Methods(http.MethodGet).Path("").Handler(getProfileHandler(endpoints.getProfile, options...))
	// TODO:
	// 1) update doctor profile
	// 2) delete doctor profile
}

func decodeCreateProfile(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateProfileInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}
