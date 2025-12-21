package mydeptdocs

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

// swagger:route GET /user/dept-admin/departments/{my_doc_dept_id}/doctors/{doc_dept_id} DEPT-ADMIN.Departments.Doctors getDoctorForDeptAdmin
//
// # Get info on a doctor of a department
//
// Responses:
//
//	200: getDoctorDepartmentResponseForDeptAdmin
func getDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/dept-admin/departments/{my_doc_dept_id}/doctors DEPT-ADMIN.Departments.Doctors getManyDoctorsForDeptAdmin
//
// # Get all doctors of a department
//
// Responses:
//
//	200: getManyDoctorDepartmentsResponseForDeptAdmin
func getManyDoctorDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDoctorDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PATCH /user/dept-admin/departments/{my_doc_dept_id}/doctors/{doc_dept_id}/status DEPT-ADMIN.Departments.Doctors setDoctorDepartmentActiveStatusForDeptAdmin
//
// # Set status of a doctor in a department - Active/Inactive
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{doc_dept_id}").Handler(getDoctorDepartmentHandler(endpoints.getDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorDepartmentsHandler(endpoints.getManyDoctorDepartments, options...))
	router.Methods(http.MethodPatch).Path("/{doc_dept_id}/status").Handler(setDoctorDepartmentActiveStatusHandler(endpoints.setDoctorDepartmentActiveStatus, options...))
	// TODO: set doctor as department admin
}

func decodeGetDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	myDocDeptId, ok := mux.Vars(r)["my_doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (my_doc_dept_id)")
	}

	_, err := uuid.Parse(myDocDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err = uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorDepartmentInput{
		MyDoctorDepartmentID: myDocDeptId,
		DoctorDepartmentID:   docDeptId,
	}, nil
}

func decodeGetManyDoctorDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	myDocDeptId, ok := mux.Vars(r)["my_doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (my_doc_dept_id)")
	}

	_, err := uuid.Parse(myDocDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorDepartmentsInput{
		MyDoctorDepartmentID: myDocDeptId,
	}, nil
}

func decodeSetDoctorDepartmentActiveStatus(_ context.Context, r *http.Request) (interface{}, error) {
	myDocDeptId, ok := mux.Vars(r)["my_doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (my_doc_dept_id)")
	}

	_, err := uuid.Parse(myDocDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err = uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetDoctorDepartmentActiveStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.MyDoctorDepartmentID = myDocDeptId
	input.DoctorDepartmentID = docDeptId

	return input, nil
}
