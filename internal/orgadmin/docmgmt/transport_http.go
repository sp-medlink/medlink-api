package docmgmt

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/me/organizations/{org_id}/departments/{dep_id}/doctors/{doc_dep_id} ORG-ADMINS.Doctors getDoctor
//
// # Get info on a doctor of a department of one of my organizations
//
// Responses:
//
//	200: adminGetDoctorResponse
func getDoctorHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctor,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/me/organizations/{org_id}/departments/{dep_id}/doctors/{doc_dep_id} ORG-ADMINS.Doctors removeDoctor
//
// # Remove a doctor from a department of one of my organizations
//
// Responses:
//
//	200:
func removeDoctorHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeRemoveDoctor,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/me/organizations/{org_id}/departments/{dep_id}/doctors ORG-ADMINS.Doctors getManyDoctors
//
// # Get all doctors of a department of one of my organizations
//
// Responses:
//
//	200: adminGetManyDoctorsResponse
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
	router.Methods(http.MethodDelete).Path("/{doc_dep_id}").Handler(removeDoctorHandler(endpoints.removeDoctor, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsHandler(endpoints.getManyDoctors, options...))
}

func decodeGetDoctor(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorInput{DoctorDepartmentID: docDepId}, nil
}

func decodeGetManyDoctors(_ context.Context, r *http.Request) (interface{}, error) {
	depId, ok := mux.Vars(r)["dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorsInput{DepartmentID: depId}, nil
}

func decodeRemoveDoctor(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return RemoveDoctorInput{DoctorDepartmentID: docDepId}, nil
}
