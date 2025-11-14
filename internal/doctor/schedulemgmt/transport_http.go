package schedulemgmt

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

// swagger:route POST /user/me/doctor/departments/{doc_dep_id}/schedule DOCTORS.Schedule createDoctorSchedule
//
// # Create schedule for myself in a department
//
// Responses:
//
//	200: createDoctorScheduleResponse
func createDoctorScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorSchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/me/doctor/departments/{doc_dep_id}/schedule DOCTORS.Schedule getManyDoctorsSchedule
//
// # Get my schedule in a department
//
// Responses:
//
//	200: getManyDoctorsScheduleResponse
func getManyDoctorsScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDoctorsSchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDoctorScheduleHandler(endpoints.createDoctorSchedule, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsScheduleHandler(endpoints.getManyDoctorsSchedule, options...))
}

func decodeCreateDoctorSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateDoctorScheduleInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDepId

	return input, nil
}

func decodeGetManyDoctorsSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorsScheduleInput{DoctorDepartmentID: docDepId}, nil
}
