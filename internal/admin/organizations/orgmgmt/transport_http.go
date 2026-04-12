package orgmgmt

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/admin/organizations/{org_id} ADMIN.Organizations getOrganizationForAdmin
//
// # Get info on an organization
//
// Responses:
//
//	200: getOrganizationResponseForAdmin
func getOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/admin/organizations ADMIN.Organizations getManyOrganizationsForAdmin
//
// # Get all existing organizations
//
// Responses:
//
//	200: getManyOrganizationsResponseForAdmin
func getManyOrganizationsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/admin/organizations/{org_id} ADMIN.Organizations deleteOrganizationForAdmin
//
// # Delete an organization
//
// Responses:
//
//	200:
func deleteOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteOrganization,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{org_id}").Handler(getOrganizationHandler(endpoints.getOrganization, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyOrganizationsHandler(endpoints.getManyOrganizations, options...))
	router.Methods(http.MethodDelete).Path("/{org_id}").Handler(deleteOrganizationHandler(endpoints.deleteOrganization, options...))
	// TODO: [endpoint] set organization active status
}

func decodeGetOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetOrganizationInput{OrganizationID: orgId}, nil
}

func decodeDeleteOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteOrganizationInput{OrganizationID: orgId}, nil
}
