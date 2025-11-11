package orgmgmt

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/organizations").Handler(kithttp.NewServer(
		endpoints.createOrganization,
		decodeCreateOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("/organizations/{id}").Handler(kithttp.NewServer(
		endpoints.getOrganization,
		decodeGetOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("/organizations").Handler(kithttp.NewServer(
		endpoints.getManyOrganizations,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	))
}

func decodeCreateOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateOrganizationInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeGetOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetOrganizationInput{OrganizationID: orgId}, nil
}
