package appointments

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/appointments").Handler(kithttp.NewServer(
		endpoints.createAppointment,
		decodeCreateAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodPut).Path("/appointments/{id}").Handler(kithttp.NewServer(
		endpoints.updateAppointment,
		decodeUpdateAppointment,
		kithelper.EmptyResponse,
		options...,
	))
}

func decodeCreateAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateAppointmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeUpdateAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	id, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(id)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateAppointmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.ID = id

	return input, nil
}
