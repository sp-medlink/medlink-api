package orgmgmt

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

// createOrganizationHandler godoc
// @Summary Create organization
// @Description Create an organization
// @Tags [ORGANIZATION ADMINS] Organizations Management
// @Accept json
// @Produce json
// @Param avatar_path body string true "AvatarPath"
// @Param name body string true "Name"
// @Param uin body string true "UIN"
// @Param address body string true "Address"
// @Param phone_number body string true "PhoneNumber"
// @Param launch_date body string true "LaunchDate"
// @Param working_hours body string true "WorkingHours"
// @Success 200 {object} CreateOrganizationResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/organizations [get]
func createOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getOrganizationHandler godoc
// @Summary Get info on an organization
// @Description Get info on one of my organizations
// @Tags [ORGANIZATION ADMINS] Organizations Management
// @Produce json
// @Success 200 {object} GetOrganizationResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/organizations/{org_id} [get]
func getOrganizationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetOrganization,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getManyOrganizationsHandler godoc
// @Summary Get all my organizations
// @Description Get all organizations I manage
// @Tags [ORGANIZATION ADMINS] Organizations Management
// @Produce json
// @Success 200 {object} GetManyOrganizationsResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/organizations [get]
func getManyOrganizationsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createOrganizationHandler(endpoints.createOrganization, options...))
	router.Methods(http.MethodGet).Path("/{id}").Handler(getOrganizationHandler(endpoints.getOrganization, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyOrganizationsHandler(endpoints.getManyOrganizations, options...))
}

func decodeCreateOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateOrganizationInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeGetOrganization(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetOrganizationInput{OrganizationID: orgId}, nil
}
