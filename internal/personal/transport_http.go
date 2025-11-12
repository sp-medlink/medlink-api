package personal

import (
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/me").Handler(kithttp.NewServer(
		endpoints.getPersonalProfile,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	))
}
