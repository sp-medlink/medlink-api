package depmgmt

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// createDepartmentHandler godoc
// @Summary Create department for organization
// @Description Create a department for one of my organizations
// @Tags [ORGANIZATION ADMINS] Departments Management
// @Accept json
// @Produce json
// @Param name body string true "Name"
// @Param code body string true "Code"
// @Success 200 {object} CreateDepartmentResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/organizations/{org_id}/departments [post]
func createDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getDepartmentHandler godoc
// @Summary Get info on a department
// @Description Get info on a department of one of my organizations
// @Tags [ORGANIZATION ADMINS] Departments Management
// @Produce json
// @Success 200 {object} GetDepartmentResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/organizations/{org_id}/departments/{dep_id} [get]
func getDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getManyDepartmentsHandler godoc
// @Summary Get all departments of an organization
// @Description Get all departments of one of my organizations
// @Tags [ORGANIZATION ADMINS] Departments Management
// @Produce json
// @Success 200 {object} GetManyDepartmentsResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/organizations/{org_id}/departments [get]
func getManyDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDepartments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDepartmentHandler(endpoints.createDepartment, options...))
	router.Methods(http.MethodGet).Path("/{id}").Handler(getDepartmentHandler(endpoints.getDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDepartmentsHandler(endpoints.getManyDepartments, options...))
}

func decodeCreateDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.OrganizationID = orgId

	return input, nil
}

func decodeGetDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	depId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(depId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDepartmentInput{DepartmentID: depId}, nil
}

func decodeGetManyDepartments(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDepartmentsInput{OrganizationID: orgId}, nil
}
