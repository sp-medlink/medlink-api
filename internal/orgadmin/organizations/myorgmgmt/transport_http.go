package myorgmgmt

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route POST /user/org-admin/requests ORG-ADMIN.MyRequests createOrgRequestForOrgAdmin
//
// # Create a request to create an organization
//
// Responses:
//
//	200: createOrganizationResponseForOrgAdmin
func createOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id} ORG-ADMIN.Organizations getOrganization
//
// # Get info on one of my organizations
//
// Responses:
//
//	200: getOrganizationResponse
func getOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations ORG-ADMIN.Organizations getManyOrganizations
//
// # Get all my organizations
//
// Responses:
//
//	200: getManyOrganizationsResponse
func getManyOrganizationsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PUT /user/org-admin/organizations/{org_id} ORG-ADMIN.Organizations updateOrganization
//
// # Update one of my organizations
//
// Responses:
//
//	200:
func updateOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateOrganization,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route DELETE /user/org-admin/organizations/{org_id} ORG-ADMIN.Organizations deleteOrganization
//
// # Delete one of my organizations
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

// swagger:route PATCH /user/org-admin/organizations/{org_id}/status ORG-ADMIN.Organizations setOrganizationStatus
//
// # Set status for one of my organizations - Active/Inactive
//
// Responses:
//
//	200:
func setOrganizationStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetOrganizationStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/requests/{req_id} ORG-ADMIN.MyRequests getDDRequest
//
// # Get one request
//
// Responses:
//
//	200: getDDRequestResponseForDoctor
func getOrgRequestHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetOrgRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/requests ORG-ADMIN.MyRequests getManyDDRequestsForOrgAdmin
//
// # Get all requests
//
// Responses:
//
//	200: getManyDDRequestsResponseForDoctor
func getManyOrgRequestsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func makePath(subpath string) string {
	return "/organizations" + subpath
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/requests").Handler(createOrganizationHandler(endpoints.createOrganization, options...))
	router.Methods(http.MethodGet).Path(makePath("/{org_id}")).Handler(getOrganizationHandler(endpoints.getOrganization, options...))
	router.Methods(http.MethodGet).Path(makePath("")).Handler(getManyOrganizationsHandler(endpoints.getManyOrganizations, options...))
	router.Methods(http.MethodPut).Path(makePath("/{org_id}")).Handler(updateOrganizationHandler(endpoints.updateOrganization, options...))
	router.Methods(http.MethodDelete).Path(makePath("/{org_id}")).Handler(deleteOrganizationHandler(endpoints.deleteOrganization, options...))
	router.Methods(http.MethodPatch).Path(makePath("/{org_id}/status")).Handler(setOrganizationStatusHandler(endpoints.setOrganizationStatus, options...))
	router.Methods(http.MethodGet).Path("/requests/{req_id}").Handler(getOrgRequestHandler(endpoints.getOrgRequest, options...))
	router.Methods(http.MethodGet).Path("/requests").Handler(getManyOrgRequestsHandler(endpoints.getManyOrgRequests, options...))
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

func decodeUpdateOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateOrganizationInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId

	return input, nil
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

func decodeSetOrganizationStatus(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetOrganizationActiveStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId

	return input, nil
}

func decodeGetOrgRequest(_ context.Context, r *http.Request) (interface{}, error) {
	reqId, ok := mux.Vars(r)["req_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (req_id)")
	}

	_, err := uuid.Parse(reqId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetOrgRequestInput{RequestID: reqId}, nil
}
