package myappts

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

// swagger:route POST /user/me/appointments USER.MyAppointments createAppointment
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

// swagger:route GET /user/me/appointments/{appt_id} USER.MyAppointments getAppointment
//
// # Get info on an appointment
//
// Responses:
//
//	200: getAppointmentResponseForUser
func getAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/me/appointments USER.MyAppointments getAppointmentsHistory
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

// swagger:route PUT /user/me/appointments/{appt_id} USER.MyAppointments updateAppointment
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

// swagger:route PATCH /user/me/appointments/{appt_id}/cancel USER.MyAppointments cancelAppointment
//
// # Cancel one of my appointments
//
// Responses:
//
//	200:
func cancelAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCancelAppointment,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route DELETE /user/me/appointments/{appt_id} USER.MyAppointments deleteAppointment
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

// swagger:route GET /user/me/appointments/{appt_id}/vc USER.MyAppointments getVCToken
//
// # Get video call token for an appointment
//
// Responses:
//
//	200: getVCTokenResponseForUser
func getVCTokenHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetVCToken,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createAppointmentHandler(endpoints.createAppointment, options...))
	router.Methods(http.MethodGet).Path("/{appt_id}").Handler(getAppointmentHandler(endpoints.getAppointment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getAppointmentsHistoryHandler(endpoints.getAppointmentsHistory, options...))
	router.Methods(http.MethodPut).Path("/{appt_id}").Handler(updateAppointmentHandler(endpoints.updateAppointment, options...))
	router.Methods(http.MethodPatch).Path("/{appt_id}/cancel").Handler(cancelAppointmentHandler(endpoints.cancelAppointment, options...))
	router.Methods(http.MethodDelete).Path("/{appt_id}").Handler(deleteAppointmentHandler(endpoints.deleteAppointment, options...))
	router.Methods(http.MethodGet).Path("/{appt_id}/vc").Handler(getVCTokenHandler(endpoints.getVCToken, options...))
}

var (
	ErrInvalidApptID  = herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
	ErrInvalidReqBody = herodot.ErrBadRequest.WithReason("Invalid request body")
)

func decodeCreateAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateAppointmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, ErrInvalidReqBody
	}
	defer r.Body.Close()

	return input, nil
}

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptID
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetAppointmentInput{AppointmentID: apptId}, nil
}

func decodeUpdateAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptID
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateAppointmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, ErrInvalidReqBody
	}
	defer r.Body.Close()

	input.AppointmentID = apptId

	return input, nil
}

func decodeCancelAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptID
	}

	if _, err := uuid.Parse(apptId); err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CancelAppointmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, ErrInvalidReqBody
	}
	defer r.Body.Close()

	input.AppointmentID = apptId

	return input, nil
}

func decodeDeleteAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptID
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteAppointmentInput{AppointmentID: apptId}, nil
}

func decodeGetVCToken(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptID
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetVCTokenInput{AppointmentID: apptId}, nil
}
