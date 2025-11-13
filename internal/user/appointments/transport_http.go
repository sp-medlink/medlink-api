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
	router.Methods(http.MethodPost).Path("").Handler(kithttp.NewServer(
		endpoints.createAppointment,
		decodeCreateAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("/{id}").Handler(kithttp.NewServer(
		endpoints.getAppointment,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("").Handler(kithttp.NewServer(
		endpoints.getAppointmentsHistory,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodPut).Path("/{id}").Handler(kithttp.NewServer(
		endpoints.updateAppointment,
		decodeUpdateAppointment,
		kithelper.EmptyResponse,
		options...,
	))

	router.Methods(http.MethodDelete).Path("/{id}").Handler(kithttp.NewServer(
		endpoints.deleteAppointment,
		decodeDeleteAppointment,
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

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetAppointmentInput{AppointmentID: apptId}, nil
}

func decodeUpdateAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateAppointmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.AppointmentID = apptId

	return input, nil
}

func decodeDeleteAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteAppointmentInput{AppointmentID: apptId}, nil
}
