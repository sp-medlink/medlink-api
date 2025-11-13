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
)

// GetAppointment godoc
// @Summary Get info on an appointment
// @Description Get info on an appointment by id
// @Tags [DOCTORS] Appointment Management
// @Accept json
// @Produce json
// @Param request body GetAppointmentInput
// @Success 200 {object} GetAppointmentResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments/{doc_dep_id}/appointments/{id} [get]
func getAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// GetManyAppointments godoc
// @Summary Get all my (doctor) appointments
// @Description Get all my (doctor) appointments in this department/organization
// @Tags [DOCTORS] Appointment Management
// @Accept json
// @Produce json
// @Param request body GetManyAppointmentsInput
// @Success 200 {object} GetManyAppointmentsResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments/{doc_dep_id}/appointments [get]
func getManyAppointmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyAppointments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// SetAppointmentStatus godoc
// @Summary Set appointment status to "On Schedule/Cancelled"
// @Description Set status of an appointment to "On Schedule/Cancelled"
// @Tags [DOCTORS] Appointment Management
// @Accept json
// @Produce json
// @Param request body SetAppointmentStatusInput
// @Success 200 {object} nil
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments/{doc_dep_id}/appointments/{id} [patch]
func setAppointmentStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetAppointmentStatus,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{id}").Handler(getAppointmentHandler(endpoints.getAppointment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyAppointmentsHandler(endpoints.getManyAppointments, options...))
	router.Methods(http.MethodPatch).Path("/{id}").Handler(setAppointmentStatusHandler(endpoints.setAppointmentStatus, options...))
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

func decodeGetManyAppointments(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyAppointmentsInput{DoctorDepartmentID: docDepId}, nil
}

func decodeSetAppointmentStatus(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetAppointmentStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.AppointmentID = apptId

	return input, nil
}
