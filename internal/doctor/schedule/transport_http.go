package schedule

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

// swagger:route POST /user/me/doctor/departments/{doc_dep_id}/schedule DOCTORS.Schedule createSchedule
//
// # Create schedule for myself in a department
//
// Responses:
//
//	200:
func createScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorSchedule,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/me/doctor/departments/{doc_dep_id}/schedule DOCTORS.Schedule getManySchedule
//
// # Get my schedule in a department
//
// Responses:
//
//	200: getManyScheduleResponse
func getManyScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManySchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createScheduleHandler(endpoints.createSchedule, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyScheduleHandler(endpoints.getManySchedule, options...))
	// TODO:
	// 1) update schedule
	// 2) delete schedule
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

	var input CreateScheduleInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDepId

	return input, nil
}

func decodeGetManySchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyScheduleInput{DoctorDepartmentID: docDepId}, nil
}
