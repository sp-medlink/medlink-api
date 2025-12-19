package myprofile

import (
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/me USERS.Profile getProfile
//
// # Get info on my user profile
//
// Responses:
//
//	200: getProfileResponseForUser
func getPersonalProfileHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/me").Handler(getPersonalProfileHandler(endpoints.getPersonalProfile, options...))
	// TODO:
	// 1) update profile
	// 2) delete profile
}
