package orgrequests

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

// swagger:route POST /user/admin/organizations/requests/{req_id}/status ADMIN.Organizations.Requests createORStatusForAdmin
//
// # Approve/reject a request to create an organization (STATUS = 1 -> APPROVE, STATUS = 2 -> REJECT)
//
// Responses:
//
//	200:
func createOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateOrganization,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/admin/organizations/requests/{req_id} ADMIN.Organizations.Requests getDDRequestForAdmin
//
// # Get one request
//
// Responses:
//
//	200: getOrgRequestResponseForAdmin
func getOrgRequestHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetOrgRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/admin/organizations/requests ADMIN.Organizations.Requests getManyDDRequestsForAdmin
//
// # Get all requests
//
// Responses:
//
//	200: getManyOrgRequestsResponseForAdmin
func getManyOrgRequestsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/{req_id}/status").Handler(createOrganizationHandler(endpoints.createORStatus, options...))
	router.Methods(http.MethodGet).Path("/{req_id}").Handler(getOrgRequestHandler(endpoints.getOrgRequest, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyOrgRequestsHandler(endpoints.getManyOrgRequests, options...))
}

func decodeCreateOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	reqId, ok := mux.Vars(r)["req_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (req_id)")
	}

	_, err := uuid.Parse(reqId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateOrganizationInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.RequestID = reqId

	return input, nil
}

func decodeGetOrgRequest(_ context.Context, r *http.Request) (interface{}, error) {
	reqId, ok := mux.Vars(r)["req_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (req_id)")
	}

	_, err := uuid.Parse(reqId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetOrgRequestInput{RequestID: reqId}, nil
}
