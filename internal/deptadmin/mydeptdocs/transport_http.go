package mydeptdocs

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

func getDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func removeDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeRemoveDoctorDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

func getManyDoctorDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDoctorDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{doc_dep_id}").Handler(getDoctorDepartmentHandler(endpoints.getDoctorDepartment, options...))
	router.Methods(http.MethodDelete).Path("/{doc_dep_id}").Handler(removeDoctorDepartmentHandler(endpoints.removeDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorDepartmentsHandler(endpoints.getManyDoctorDepartments, options...))
	// TODO: set doctor-department status (active/inactive)
}

func decodeGetDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	depId, ok := mux.Vars(r)["dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(depId)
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
		DepartmentID:       depId,
		DoctorDepartmentID: docDepId,
	}, nil
}

func decodeGetManyDoctorDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	depId, ok := mux.Vars(r)["dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorDepartmentsInput{
		DepartmentID: depId,
	}, nil
}

func decodeRemoveDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	depId, ok := mux.Vars(r)["dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(depId)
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

	return RemoveDoctorDepartmentInput{
		DepartmentID:       depId,
		DoctorDepartmentID: docDepId,
	}, nil
}
