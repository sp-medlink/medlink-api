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

// swagger:route GET /user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id} DEPT-ADMIN.Departments.Doctors getDoctorDepartmentForDeptAdmin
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

// swagger:route GET /user/dept-admin/departments/{dept_id}/doctors DEPT-ADMIN.Departments.Doctors getManyDoctorDepartmentsForDeptAdmin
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

// swagger:route DELETE /user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id} DEPT-ADMIN.Departments.Doctors deleteDoctorDepartmentForDeptAdmin
//
// # Remove a doctor from a department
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

// swagger:route PATCH /user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id}/status DEPT-ADMIN.Departments.Doctors setDoctorDepartmentActiveStatusForDeptAdmin
//
// # Set status for a doctor - Active/Inactive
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
	router.Methods(http.MethodDelete).Path("/{doc_dept_id}").Handler(deleteDoctorDepartmentHandler(endpoints.deleteDoctorDepartment, options...))
}

func decodeGetDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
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
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
	}, nil
}

func decodeGetManyDoctorDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorDepartmentsInput{
		DepartmentID: deptId,
	}, nil
}

func decodeDeleteDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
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

	return DeleteDoctorDepartmentInput{
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
	}, nil
}

func decodeSetDoctorDepartmentActiveStatus(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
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

	input.DepartmentID = deptId
	input.DoctorDepartmentID = docDeptId

	return input, nil
}
