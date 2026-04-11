package mydeptmgmt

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

// swagger:route GET /user/dept-admin/departments/{dept_id} DEPT-ADMIN.Departments getDepartmentForDeptAdmin
//
// # Get info on a department
//
// Responses:
//
//	200: getDepartmentResponseForDeptAdmin
func getDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PATCH /user/dept-admin/departments/{dept_id}/status DEPT-ADMIN.Departments setDepartmentStatusForDeptAdmin
//
// # Set status for a department - Active/Inactive
//
// Responses:
//
//	200:
func setDepartmentStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetDepartmentStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route PUT /user/dept-admin/departments/{dept_id} DEPT-ADMIN.Departments updateDepartmentForDeptAdmin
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{dept_id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodPut).Path("/{dept_id}").Handler(updateDepartmentHandler(endpoints.updateDepartment, options...))
	router.Methods(http.MethodPatch).Path("/{dept_id}/status").Handler(setDepartmentStatusHandler(endpoints.setDepartmentStatus, options...))
}

func decodeGetDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDepartmentInput{
		DepartmentID: deptId,
	}, nil
}

func decodeSetDepartmentStatus(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetDepartmentActiveStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DepartmentID = deptId

	return input, nil
}

func decodeUpdateDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DepartmentID = deptId

	return input, nil
}
