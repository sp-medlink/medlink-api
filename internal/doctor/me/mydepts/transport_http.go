package mydepts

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

// swagger:route POST /user/doctor/requests DOCTOR.MyRequests createDDRequest
//
// # Create request to assign myself to a department
//
// Responses:
//
//	200: createDoctorDepartmentResponse
func createDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/departments/{doc_dept_id} DOCTOR.MyDepartments getDoctorDepartment
//
// # Get info on a department I'm assigned to
//
// Responses:
//
//	200: getDoctorDepartmentResponseForDoctor
func getDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/departments DOCTOR.MyDepartments getManyDoctorDepartments
//
// # Get all departments I'm assigned to
//
// Responses:
//
//	200: getManyDoctorDepartmentsResponseForDoctor
func getManyDoctorsDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PUT /user/doctor/departments/{doc_dept_id} DOCTOR.MyDepartments updateDoctorDepartment
//
// # Update info of my profile in a department
//
// Responses:
//
//	200:
func updateDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateDoctorDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route DELETE /user/doctor/departments/{doc_dept_id} DOCTOR.MyDepartments deleteDoctorDepartment
//
// # Remove my profile in a department
//
// Responses:
//
//	200:
func deleteDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteDoctorDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route PATCH /user/doctor/departments/{doc_dept_id}/status DOCTOR.MyDepartments setDoctorDepartmentActiveStatus
//
// # Set status of my profile in a department - Active/Inactive
//
// Responses:
//
//	200:
func setDoctorDepartmentActiveStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetDoctorDepartmentActiveStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/requests/{req_id} DOCTOR.MyRequests getDDRequest
//
// # Get one request
//
// Responses:
//
//	200: getDDRequestResponseForDoctor
func getDDRequestHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDDRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/requests DOCTOR.MyRequests getManyDDRequests
//
// # Get all requests
//
// Responses:
//
//	200: getManyDDRequestsResponseForDoctor
func getManyDDRequestsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func makePath(subpath string) string {
	return "/departments" + subpath
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/requests").Handler(createDoctorDepartmentHandler(endpoints.createDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path(makePath("/{doc_dept_id}")).Handler(getDoctorDepartmentHandler(endpoints.getDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path(makePath("")).Handler(getManyDoctorsDepartmentsHandler(endpoints.getManyDoctorsDepartments, options...))
	router.Methods(http.MethodPut).Path(makePath("/{doc_dept_id}")).Handler(updateDoctorDepartmentHandler(endpoints.updateDoctorDepartment, options...))
	router.Methods(http.MethodDelete).Path(makePath("/{doc_dept_id}")).Handler(deleteDoctorDepartmentHandler(endpoints.deleteDoctorDepartment, options...))
	router.Methods(http.MethodPatch).Path(makePath("/{doc_dept_id}/status")).Handler(setDoctorDepartmentActiveStatusHandler(endpoints.setDoctorDepartmentActiveStatus, options...))
	router.Methods(http.MethodGet).Path("/requests/{req_id}").Handler(getDDRequestHandler(endpoints.getDDRequest, options...))
	router.Methods(http.MethodGet).Path("/requests").Handler(getManyDDRequestsHandler(endpoints.getManyDDRequests, options...))
}

func decodeCreateDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateDoctorDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeGetDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorDepartmentInput{DoctorDepartmentID: docDeptId}, nil
}

func decodeUpdateDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateDoctorDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId

	return input, nil
}

func decodeDeleteDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteDoctorDepartmentInput{DoctorDepartmentID: docDeptId}, nil
}

func decodeSetDoctorDepartmentActiveStatus(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetDoctorDepartmentActiveStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId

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
