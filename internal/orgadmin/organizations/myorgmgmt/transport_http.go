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

// swagger:route POST /user/org-admin/organizations ORG-ADMINS.Organizations createOrganization
//
// # Create an organization
//
// Responses:
//
//	200: createOrganizationResponse
func createOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id} ORG-ADMINS.Organizations getOrganization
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

// swagger:route GET /user/org-admin/organizations ORG-ADMINS.Organizations getManyOrganizations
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

// swagger:route PUT /user/org-admin/organizations/{org_id} ORG-ADMINS.Organizations updateOrganization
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

// swagger:route DELETE /user/org-admin/organizations/{org_id} ORG-ADMINS.Organizations deleteOrganization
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

// swagger:route PATCH /user/org-admin/organizations/{org_id}/status ORG-ADMINS.Organizations setOrganizationStatus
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createOrganizationHandler(endpoints.createOrganization, options...))
	router.Methods(http.MethodGet).Path("/{org_id}").Handler(getOrganizationHandler(endpoints.getOrganization, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyOrganizationsHandler(endpoints.getManyOrganizations, options...))
	router.Methods(http.MethodPut).Path("/{org_id}").Handler(updateOrganizationHandler(endpoints.updateOrganization, options...))
	router.Methods(http.MethodDelete).Path("/{org_id}").Handler(deleteOrganizationHandler(endpoints.deleteOrganization, options...))
	router.Methods(http.MethodPatch).Path("/{org_id}/status").Handler(setOrganizationStatusHandler(endpoints.setOrganizationStatus, options...))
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

	var input SetOrganizationStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId

	return input, nil
}
