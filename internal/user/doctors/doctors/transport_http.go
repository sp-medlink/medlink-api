package doctors

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id} USER.Organizations.Departments.Doctors getDoctor
//
// # Get info on a doctor
//
// Responses:
//
//	200: getDoctorDepartmentResponseForUser
func getDoctorHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctor,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /organizations/{org_id}/departments/{dept_id}/doctors USER.Organizations.Departments.Doctors getManyDoctors
//
// # Get all doctors of a department
//
// Responses:
//
//	200: getManyDoctorDepartmentsResponseForUser
func getManyDoctorsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDoctors,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{doc_dept_id}").Handler(getDoctorHandler(endpoints.getDoctor, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsHandler(endpoints.getManyDoctors, options...))
}

func decodeGetDoctor(_ context.Context, r *http.Request) (interface{}, error) {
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

	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err = uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorDepartmentInput{
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
	}, nil
}

func decodeGetManyDoctors(_ context.Context, r *http.Request) (interface{}, error) {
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

	return GetManyDoctorDepartmentsInput{
		OrganizationID: orgId,
		DepartmentID:   deptId,
	}, nil
}
