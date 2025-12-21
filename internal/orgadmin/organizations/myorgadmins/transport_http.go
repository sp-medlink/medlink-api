package myorgadmins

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

// swagger:route POST /user/org-admin/organizations/{org_id}/admins ORG-ADMINS.Organizations.Admins createOrgAdmin
//
// # Assign an admin to my organization
//
// Responses:
//
//	200:
func createOrgAdminHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateOrgAdmin,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id}/admins ORG-ADMINS.Organizations.Admins getManyOrgAdminsForOrgAdmin
//
// # Get all admins of my organization
//
// Responses:
//
//	200: getManyOrgAdminsResponseForOrgAdmin
func getManyOrgAdminsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyOrgAdmins,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/org-admin/organizations/{org_id}/admins/{user_id} ORG-ADMINS.Organizations.Admins deleteOrgAdmin
//
// # Remove an admin from my organization
//
// Responses:
//
//	200:
func deleteOrgAdminHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteOrgAdmin,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createOrgAdminHandler(endpoints.createOrgAdmin, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyOrgAdminsHandler(endpoints.getManyOrgAdmins, options...))
	router.Methods(http.MethodDelete).Path("/{user_id}").Handler(deleteOrgAdminHandler(endpoints.deleteOrgAdmin, options...))
}

func decodeCreateOrgAdmin(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateOrgAdminInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId

	return input, nil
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

func decodeDeleteOrgAdmin(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	userId, ok := mux.Vars(r)["user_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (user_id)")
	}

	_, err = uuid.Parse(userId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteOrgAdminInput{
		OrganizationID: orgId,
		UserID:         userId,
	}, nil
}
