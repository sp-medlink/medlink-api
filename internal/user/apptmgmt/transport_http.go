package apptmgmt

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

// swagger-ui:route POST /user/me/appointments USERS.Appointments createAppointment
//
// # Create an appointment
//
// Responses:
//
//	200: createAppointmentResponse
func createAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger-ui:route GET /user/me/appointments/{id} USERS.Appointments getAppointment
//
// # Get info on an appointment
//
// Responses:
//
//	200: getAppointmentResponse
func getAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger-ui:route GET /user/me/appointments USERS.Appointments getAppointmentsHistory
//
// # Get my appointments history
//
// Responses:
//
//	200: getAppointmentsHistoryResponse
func getAppointmentsHistoryHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger-ui:route PUT /user/me/appointments/{id} USERS.Appointments updateAppointment
//
// # Update an appointment
//
// Responses:
//
//	200:
func updateAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateAppointment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger-ui:route DELETE /user/me/appointments/{id} USERS.Appointments deleteAppointment
//
// # Delete an appointment
//
// Responses:
//
//	200:
func deleteAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteAppointment,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createAppointmentHandler(endpoints.createAppointment, options...))
	router.Methods(http.MethodGet).Path("/{id}").Handler(getAppointmentHandler(endpoints.getAppointment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getAppointmentsHistoryHandler(endpoints.getAppointmentsHistory, options...))
	router.Methods(http.MethodPut).Path("/{id}").Handler(updateAppointmentHandler(endpoints.updateAppointment, options...))
	router.Methods(http.MethodDelete).Path("/{id}").Handler(deleteAppointmentHandler(endpoints.deleteAppointment, options...))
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
