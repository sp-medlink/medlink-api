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

// swagger:route POST /user/doctor/departments DOCTORS.Departments createDoctorDepartment
//
// # Assign myself to a department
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

// swagger:route GET /user/doctor/departments/{doc_dept_id} DOCTORS.Departments getDoctorDepartment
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

// swagger:route GET /user/doctor/departments DOCTORS.Departments getManyDoctorDepartments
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDoctorDepartmentHandler(endpoints.createDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("/{doc_dept_id}").Handler(getDoctorDepartmentHandler(endpoints.getDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsDepartmentsHandler(endpoints.getManyDoctorsDepartments, options...))
	// TODO:
	// 1) update doctor-department
	// 2) delete doctor-department
	// 3) set doctor-department status (active/inactive)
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
