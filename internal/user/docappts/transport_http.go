package docappts

import (
	"context"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(kithttp.NewServer(
		endpoints.getDoctorAppointmentsFromToday,
		decodeGetDoctorAppointmentsFromToday,
		kithttp.EncodeJSONResponse,
		options...,
	))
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
