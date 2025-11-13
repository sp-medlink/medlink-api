package apptmgmt

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{id}").Handler(kithttp.NewServer(
		endpoints.getAppointment,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodGet).Path("").Handler(kithttp.NewServer(
		endpoints.getManyAppointments,
		decodeGetManyAppointments,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodPatch).Path("/{id}").Handler(kithttp.NewServer(
		endpoints.setAppointmentStatus,
		decodeSetAppointmentStatus,
		kithttp.EncodeJSONResponse,
		options...,
	))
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
