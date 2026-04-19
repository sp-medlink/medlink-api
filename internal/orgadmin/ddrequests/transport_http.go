package ddrequests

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

// swagger:route POST /user/org-admin/organizations/{org_id}/requests/{req_id}/status ORG-ADMIN.Organizations.Doctors.Requests createDDRStatusForOrgAdmin
//
// # Approve/reject request to assign doctor to department (STATUS = 1 -> APPROVE, STATUS = 2 -> REJECT)
//
// Responses:
//
//	200:
func createDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorDepartment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id}/requests/{req_id} ORG-ADMIN.Organizations.Doctors.Requests getDDRequestForOrgAdmin
//
// # Get one request
//
// Responses:
//
//	200: getDDRequestResponseForOrgAdmin
func getDDRequestHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDDRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/org-admin/organizations/{org_id}/requests ORG-ADMIN.Organizations.Doctors.Requests getManyDDRequestsForOrgAdmin
//
// # Get all requests
//
// Responses:
//
//	200: getManyDDRequestsResponseForOrgAdmin
func getManyDDRequestsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDDRequests,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/{req_id}/status").Handler(createDoctorDepartmentHandler(endpoints.createDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("/{req_id}").Handler(getDDRequestHandler(endpoints.getDDRequest, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDDRequestsHandler(endpoints.getManyDDRequests, options...))
}

func decodeCreateDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	reqId, ok := mux.Vars(r)["req_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (req_id)")
	}

	_, err := uuid.Parse(reqId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateDoctorDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.RequestID = reqId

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

func decodeGetManyDDRequests(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDDRequestsInput{OrganizationID: orgId}, nil
}
