package admins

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

// swagger:route POST /user/admin/admins ADMIN.Admins createAdminForAdmin
//
// # Add an admin to the platform
//
// Responses:
//
//	200:
func createAdminHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateAdmin,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/admin/admins ADMIN.Admins getManyAdminsForAdmin
//
// # Get all admins of the platform
//
// Responses:
//
//	200: getManyAdminsResponseForAdmin
func getManyAdminsResponseHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/admin/admins/{user_id} ADMIN.Admins deleteAdminForAdmin
//
// # Remove an admin
//
// Responses:
//
//	200:
func deleteAdminHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteAdmin,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createAdminHandler(endpoints.createAdmin, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyAdminsResponseHandler(endpoints.getManyAdmins, options...))
	router.Methods(http.MethodDelete).Path("/{user_id}").Handler(deleteAdminHandler(endpoints.deleteAdmin, options...))
}

func decodeCreateAdmin(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateAdminInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeDeleteAdmin(_ context.Context, r *http.Request) (interface{}, error) {
	userId, ok := mux.Vars(r)["user_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (user_id)")
	}

	_, err := uuid.Parse(userId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteAdminInput{
		UserID: userId,
	}, nil
}
