package personal

import (
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger-ui:route GET /user/me USERS.Profile getPersonalProfile
//
// # Get info on my user profile
//
// Responses:
//
//	200: getPersonalProfileResponse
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
}
