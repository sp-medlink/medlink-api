package docappts

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger-ui:route GET /organizations/{org_id}/departments/{dep_id}/doctors/{doc_dep_id}/appointments USERS.DoctorAppointments getDoctorAppointmentsFromToday
//
// # Get all appointments of a doctor from today
//
// Responses:
//
//	200: getDoctorAppointmentsFromTodayResponse
func getDoctorAppointmentsFromTodayHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorAppointmentsFromToday,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getDoctorAppointmentsFromTodayHandler(endpoints.getDoctorAppointmentsFromToday, options...))
}

func decodeGetDoctorAppointmentsFromToday(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorAppointmentsFromTodayInput{DoctorDepartmentID: docDepId}, nil
}
