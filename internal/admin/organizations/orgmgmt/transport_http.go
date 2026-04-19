package orgmgmt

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

// swagger:route POST /user/admin/organizations ADMIN.Organizations createOrganizationForAdmin
//
// # Provision a new organization with its initial org-admin
//
// Platform-admin only. The caller (Medlink operator) does NOT become an
// admin of the created org — `initial_admin_user_id` in the body does.
// That user is auto-elevated to the `admin` base role if they don't
// already have it. All writes happen in a single transaction.
//
// Responses:
//
//	200: createOrganizationResponseForAdmin
func createOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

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
// # List every organization on the platform
//
// Platform-admin-only oversight list: returns all orgs including
// inactive ones, regardless of whether the caller is an `orgs_admins`
// of any of them.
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
	router.Methods(http.MethodPost).Path("").Handler(createOrganizationHandler(endpoints.createOrganization, options...))
	router.Methods(http.MethodGet).Path("/{org_id}").Handler(getOrganizationHandler(endpoints.getOrganization, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyOrganizationsHandler(endpoints.getManyOrganizations, options...))
	router.Methods(http.MethodDelete).Path("/{org_id}").Handler(deleteOrganizationHandler(endpoints.deleteOrganization, options...))
	// TODO: [endpoint] set organization active status
}

func decodeCreateOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateOrganizationInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	if input.InitialAdminUserID == "" {
		return nil, herodot.ErrBadRequest.WithReason("initial_admin_user_id is required")
	}
	if _, err := uuid.Parse(input.InitialAdminUserID); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("initial_admin_user_id must be a valid UUID")
	}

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
