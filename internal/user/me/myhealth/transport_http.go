package myhealth

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/me/health USER.MyHealth getMyHealth
//
// # Get my health profile (auto-creates an empty one on first read)
//
// Responses:
//
//	200: getMyHealthResponse
func getMyHealthHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, kithelper.EmptyRequest, kithttp.EncodeJSONResponse, options...)
}

// swagger:route PUT /user/me/health USER.MyHealth updateMyHealth
//
// # Update my health profile
//
// Responses:
//
//	200:
func updateMyHealthHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeUpdateMyHealth, kithelper.EmptyResponse, options...)
}

func RegisterHTTPHandlers(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getMyHealthHandler(eps.getMyHealth, options...))
	router.Methods(http.MethodPut).Path("").Handler(updateMyHealthHandler(eps.updateMyHealth, options...))
}

func decodeUpdateMyHealth(_ context.Context, r *http.Request) (interface{}, error) {
	var input UpdateMyHealthInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()
	return input, nil
}
