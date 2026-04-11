package orgdepts

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/admin/organizations/{org_id}/departments/{dept_id} ADMIN.Organizations.Departments getDepartmentForAdmin
//
// # Get info on a department
//
// Responses:
//
//	200: getDepartmentResponseForAdmin
func getDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/admin/organizations/{org_id}/departments ADMIN.Organizations.Departments getManyDepartmentsForAdmin
//
// # Get all departments of an organization
//
// Responses:
//
//	200: getManyDepartmentsResponseForAdmin
func getManyDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{dept_id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDepartmentsHandler(endpoints.getManyDepartments, options...))
	// TODO: 1) delete dept
	// 2) set dept active status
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
