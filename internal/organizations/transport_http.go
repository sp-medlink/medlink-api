package organizations

import (
	"context"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/organizations").Handler(kithttp.NewServer(
		endpoints.getManyOrganizations,
		decodeGetManyOrganizations,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("/organizations/{id}").Handler(kithttp.NewServer(
		endpoints.getOrganization,
		decodeGetOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	))
}

func decodeGetManyOrganizations(_ context.Context, r *http.Request) (interface{}, error) {
	var input GetManyOrganizationsInput

	return input, nil
}

func decodeGetOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	id, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(id)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetOrganizationInput{ID: id}, nil
}
