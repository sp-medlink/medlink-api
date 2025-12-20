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

// swagger:route GET /user/dept-admin/departments/{doc_dept_id} DEPT-ADMINS.Departments getDepartmentForDeptAdmin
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

// swagger:route PUT /user/dept-admin/departments/{doc_dept_id} DEPT-ADMINS.Departments updateDepartmentForDeptAdmin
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

// swagger:route PATCH /user/dept-admin/departments/{doc_dept_id}/status DEPT-ADMINS.Departments setDepartmentStatusForDeptAdmin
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{doc_dept_id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodPut).Path("/{doc_dept_id}").Handler(updateDepartmentHandler(endpoints.updateDepartment, options...))
	router.Methods(http.MethodPatch).Path("/{doc_dept_id}/status").Handler(setDepartmentStatusHandler(endpoints.setDepartmentStatus, options...))
}

func decodeGetDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDepartmentInput{DoctorDepartmentID: docDeptId}, nil
}

func decodeUpdateDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId

	return input, nil
}

func decodeSetDepartmentStatus(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetDepartmentStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId

	return input, nil
}
