package myrecords

import (
	"context"
	"net/http"
	"strconv"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/me/appointments/{appt_id}/encounter USER.MyRecords getMyEncounter
//
// # Read the doctor's encounter note for my appointment
//
// Responses:
//
//	200: getEncounterResponseForUser
func getEncounterHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeByAppt, kithttp.EncodeJSONResponse, options...)
}

// swagger:route GET /user/me/appointments/{appt_id}/prescriptions USER.MyRecords getMyPrescriptionsByAppt
//
// # Prescriptions issued for this appointment
//
// Responses:
//
//	200: getPrescriptionsResponseForUser
func getPrescriptionsByApptHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeByAppt, kithttp.EncodeJSONResponse, options...)
}

// swagger:route GET /user/me/prescriptions USER.MyRecords getMyPrescriptions
//
// # All prescriptions ever issued to me (paginated, default 100)
//
// Responses:
//
//	200: getPrescriptionsResponseForUser
func getAllPrescriptionsHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeAllRx, kithttp.EncodeJSONResponse, options...)
}

// Separate router groups — the caller mounts one at
// /user/me/appointments/{appt_id} and one at /user/me/prescriptions.
// Splitting avoids a tangle of mux-vars in a single subrouter.
func RegisterAppointmentSubRoutes(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/encounter").Handler(getEncounterHandler(eps.getEncounterByAppt, options...))
	router.Methods(http.MethodGet).Path("/prescriptions").Handler(getPrescriptionsByApptHandler(eps.getPrescriptionsByAppt, options...))
}

func RegisterPrescriptionsRoutes(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getAllPrescriptionsHandler(eps.getAllPrescriptions, options...))
}

func decodeByAppt(_ context.Context, r *http.Request) (interface{}, error) {
	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
	}
	if _, err := uuid.Parse(apptId); err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}
	return GetByApptInput{AppointmentID: apptId}, nil
}

func decodeAllRx(_ context.Context, r *http.Request) (interface{}, error) {
	limit := 0
	if s := r.URL.Query().Get("limit"); s != "" {
		if n, err := strconv.Atoi(s); err == nil {
			limit = n
		}
	}
	return GetAllPrescriptionsInput{Limit: limit}, nil
}
