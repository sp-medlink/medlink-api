package orgmembers

import (
	"context"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/organizations/{id}/members").Handler(kithttp.NewServer(
		endpoints.getManyOrganizationMembers,
		decodeGetManyOrganizationMembers,
		kithttp.EncodeJSONResponse,
		options...,
	))
}

func decodeGetManyOrganizationMembers(_ context.Context, r *http.Request) (interface{}, error) {
	id, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(id)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyOrganizationMembersInput{OrganizationID: id}, nil
}
