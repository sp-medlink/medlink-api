package ddrequests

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

// swagger:route POST /user/dept-admin/departments/{dept_id}/requests/{req_id}/status DEPT-ADMIN.Departments.Doctors.Requests createDDRStatusForDeptAdmin
//
// # Approve/reject request to assign doctor to department (STATUS = 1 -> APPROVE, STATUS = 2 -> REJECT)
//
// Responses:
//
//	200:
func createDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/dept-admin/departments/{dept_id}/requests/{req_id} DEPT-ADMIN.Departments.Doctors.Requests getDDRequest
//
// # Get one request
//
// Responses:
//
//	200: getDDRequestResponseForDeptAdmin
func getDDRequestHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDDRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/dept-admin/departments/{dept_id}/requests DEPT-ADMIN.Departments.Doctors.Requests getManyDDRequests
//
// # Get all requests
//
// Responses:
//
//	200: getManyDDRequestsResponseForDeptAdmin
func getManyDDRequestsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDDRequests,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/{req_id}/status").Handler(createDoctorDepartmentHandler(endpoints.createDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("/{req_id}").Handler(getDDRequestHandler(endpoints.getDDRequest, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDDRequestsHandler(endpoints.getManyDDRequests, options...))
}

func decodeCreateDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	reqId, ok := mux.Vars(r)["req_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (req_id)")
	}

	_, err := uuid.Parse(reqId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateDoctorDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.RequestID = reqId

	return input, nil
}

func decodeGetDDRequest(_ context.Context, r *http.Request) (interface{}, error) {
	reqId, ok := mux.Vars(r)["req_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (req_id)")
	}

	_, err := uuid.Parse(reqId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDDRequestInput{RequestID: reqId}, nil
}

func decodeGetManyDDRequests(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDDRequestsInput{DepartmentID: deptId}, nil
}
