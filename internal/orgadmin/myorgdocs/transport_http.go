package myorgdocs

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id} ORG-ADMINS.Doctors getDoctor
//
// # Get info on a doctor of a department of one of my organizations
//
// Responses:
//
//	200: getDoctorDepartmentResponseForOrgAdmin
func getDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id}/departments/{dept_id}/doctors ORG-ADMINS.Doctors getManyDoctors
//
// # Get all doctors of a department of one of my organizations
//
// Responses:
//
//	200: getManyDoctorDepartmentsResponseForOrgAdmin
func getManyDoctorDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDoctorDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{doc_dept_id}").Handler(getDoctorDepartmentHandler(endpoints.getDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorDepartmentsHandler(endpoints.getManyDoctorDepartments, options...))
}

func decodeGetDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	depId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDepId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err = uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorDepartmentInput{
		OrganizationID:     orgId,
		DepartmentID:       depId,
		DoctorDepartmentID: docDepId,
	}, nil
}

func decodeGetManyDoctorDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	depId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorDepartmentsInput{
		OrganizationID: orgId,
		DepartmentID:   depId,
	}, nil
}
