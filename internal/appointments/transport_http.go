package appointments

import (
	"context"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/appointments").Handler(kithttp.NewServer(
		endpoints.getManyAppointments,
		decodeGetManyAppointments,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("/appointments/{id}").Handler(kithttp.NewServer(
		endpoints.getAppointment,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodDelete).Path("/appointments/{id}").Handler(kithttp.NewServer(
		endpoints.deleteAppointment,
		decodeDeleteAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	))
}

func decodeGetManyAppointments(_ context.Context, r *http.Request) (interface{}, error) {
	var input GetManyAppointmentsInput

	return input, nil
}

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	id, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(id)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetAppointmentInput{ID: id}, nil
}

func decodeDeleteAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	id, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(id)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteAppointmentInput{ID: id}, nil
}
