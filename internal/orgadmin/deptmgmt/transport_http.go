package deptmgmt

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route POST /user/org-admin/organizations/{org_id}/departments ORG-ADMINS.Departments createDepartment
//
// # Create a department for one of my organizations
//
// Responses:
//
//	200: createDepartmentResponse
func createDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id}/departments/{dep_id} ORG-ADMINS.Departments getDepartment
//
// # Get info on a department of one of my organizations
//
// Responses:
//
//	200: getDepartmentResponseForOrgAdmin
func getDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id}/departments ORG-ADMINS.Departments getManyDepartments
//
// # Get all departments of one of my organizations
//
// Responses:
//
//	200: getManyDepartmentsResponseForOrgAdmin
func getManyDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDepartmentHandler(endpoints.createDepartment, options...))
	router.Methods(http.MethodGet).Path("/{id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDepartmentsHandler(endpoints.getManyDepartments, options...))
	// TODO: HIGH PRIORITY
	// 1) update department
	// 2) delete department
	// 3) set department status (active/inactive)
	// 4) set department admin
}

func decodeCreateDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId

	return input, nil
}

func decodeGetDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	depId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err = uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDepartmentInput{
		OrganizationID: orgId,
		DepartmentID:   depId,
	}, nil
}

func decodeGetManyDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDepartmentsInput{OrganizationID: orgId}, nil
}
