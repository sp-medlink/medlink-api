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

// swagger:route GET /organizations/{org_id}/departments/{dep_id}/doctors/{doc_dep_id} USERS.Doctors getDoctor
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

// swagger:route GET /organizations/{org_id}/departments/{dep_id}/doctors USERS.Doctors getManyDoctors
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
	router.Methods(http.MethodGet).Path("/{doc_dep_id}").Handler(getDoctorHandler(endpoints.getDoctor, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsHandler(endpoints.getManyDoctors, options...))
}

func decodeGetDoctor(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	depId, ok := mux.Vars(r)["dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err = uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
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

func decodeGetManyDoctors(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	depId, ok := mux.Vars(r)["dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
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
