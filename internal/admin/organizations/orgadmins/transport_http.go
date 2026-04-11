package orgadmins

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/admin/organizations/{org_id}/admins ADMIN.Organizations.Admins getManyOrgAdminsForAdmin
//
// # Get all admins of an organization
//
// Responses:
//
//	200: getManyOrgAdminsResponseForAdmin
func getManyOrgAdminsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyOrgAdmins,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getManyOrgAdminsHandler(endpoints.getManyOrgAdmins, options...))
	// TODO: delete org admin
}

func decodeGetManyOrgAdmins(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyOrgAdminsInput{OrganizationID: orgId}, nil
}
