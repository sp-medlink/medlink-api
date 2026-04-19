package myverification

import (
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/doctor/verification DOCTOR.MyVerification getVerificationForDoctor
//
// # Get my doctor verification status
//
// Responses:
//
//	200: getVerificationResponseForDoctor
func getVerificationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getVerificationHandler(endpoints.getVerification, options...))
}
