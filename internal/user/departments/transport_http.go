package departments

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /organizations/{org_id}/departments/{dep_id} USERS.Departments getDepartment
//
// # Get info on a department
//
// Responses:
//
//	200: getDepartmentResponseForUser
func getDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /organizations/{org_id}/departments USERS.Departments getManyDepartments
//
// # Get all departments of an organization
//
// Responses:
//
//	200: getManyDepartmentsResponseForUser
func getManyDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDepartmentsHandler(endpoints.getManyDepartments, options...))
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
