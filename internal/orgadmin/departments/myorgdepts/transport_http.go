package myorgdepts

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

// swagger:route POST /user/org-admin/organizations/{org_id}/departments ORG-ADMIN.Organizations.Departments createDepartment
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

// swagger:route GET /user/org-admin/organizations/{org_id}/departments/{dept_id} ORG-ADMIN.Organizations.Departments getDepartment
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

// swagger:route GET /user/org-admin/organizations/{org_id}/departments ORG-ADMIN.Organizations.Departments getManyDepartments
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

// swagger:route PUT /user/org-admin/organizations/{org_id}/departments/{dept_id} ORG-ADMIN.Organizations.Departments updateDepartment
//
// # Update info of a department
//
// Responses:
//
//	200:
func updateDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route DELETE /user/org-admin/organizations/{org_id}/departments/{dept_id} ORG-ADMIN.Organizations.Departments deleteDepartment
//
// # Delete a department
//
// Responses:
//
//	200:
func deleteDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route PATCH /user/org-admin/organizations/{org_id}/departments/{dept_id}/status ORG-ADMIN.Organizations.Departments setDepartmentActiveStatus
//
// # Set status for a department - Active/Inactive
//
// Responses:
//
//	200:
func setDepartmentActiveStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetDepartmentActiveStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDepartmentHandler(endpoints.createDepartment, options...))
	router.Methods(http.MethodGet).Path("/{dept_id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDepartmentsHandler(endpoints.getManyDepartments, options...))
	router.Methods(http.MethodPut).Path("/{dept_id}").Handler(updateDepartmentHandler(endpoints.updateDepartment, options...))
	router.Methods(http.MethodDelete).Path("/{dept_id}").Handler(deleteDepartmentHandler(endpoints.deleteDepartment, options...))
	router.Methods(http.MethodPatch).Path("/{dept_id}/status").Handler(setDepartmentActiveStatusHandler(endpoints.setDepartmentStatus, options...))
}

func decodeCreateDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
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
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDepartmentInput{
		OrganizationID: orgId,
		DepartmentID:   deptId,
	}, nil
}

func decodeGetManyDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDepartmentsInput{OrganizationID: orgId}, nil
}

func decodeUpdateDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId
	input.DepartmentID = deptId

	return input, nil
}

func decodeDeleteDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteDepartmentInput{
		OrganizationID: orgId,
		DepartmentID:   deptId,
	}, nil
}

func decodeSetDepartmentActiveStatus(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetDepartmentActiveStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId
	input.DepartmentID = deptId

	return input, nil
}
