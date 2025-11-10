package profile

import (
	"context"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/sp-medlink/medlink-api/internal/auth"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/me").Handler(kithttp.NewServer(
		endpoints.getPersonalProfile,
		decodeGetPersonalProfile,
		kithttp.EncodeJSONResponse,
		options...,
	))
}

func decodeGetPersonalProfile(ctx context.Context, _ *http.Request) (interface{}, error) {
	return GetPersonalProfileInput{UserID: auth.GetCurrentUser(ctx).ID}, nil
}
