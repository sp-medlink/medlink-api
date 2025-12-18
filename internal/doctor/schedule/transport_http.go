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

// swagger:route POST /user/doctor/departments/{doc_dep_id}/schedule DOCTORS.Schedule createSchedule
//
// # Create a schedule instance for myself in a department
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

// swagger:route GET /user/doctor/departments/{doc_dep_id}/schedule DOCTORS.Schedule getManySchedule
//
// # Get my schedule in a department
//
// Responses:
//
//	200: getManyScheduleResponseForDoctor
func getManyScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManySchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PUT /user/doctor/departments/{doc_dep_id}/schedule/{id} DOCTORS.Schedule updateSchedule
//
// # Update a schedule instance in a department
//
// Responses:
//
//	200:
func updateScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeUpdateSchedule,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route DELETE /user/doctor/departments/{doc_dep_id}/schedule/{id} DOCTORS.Schedule deleteSchedule
//
// # Delete a schedule instance in a department
//
// Responses:
//
//	200:
func deleteScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteSchedule,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createScheduleHandler(endpoints.createSchedule, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyScheduleHandler(endpoints.getManySchedule, options...))
	router.Methods(http.MethodPut).Path("/{id}").Handler(updateScheduleHandler(endpoints.updateSchedule, options...))
	router.Methods(http.MethodDelete).Path("/{id}").Handler(deleteScheduleHandler(endpoints.deleteSchedule, options...))
	// TODO: set schedule status (active/inactive)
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

func decodeUpdateSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	scheduleId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err = uuid.Parse(scheduleId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input UpdateScheduleInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDepId
	input.ScheduleID = scheduleId

	return input, nil
}

func decodeDeleteSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	scheduleId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err = uuid.Parse(scheduleId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteScheduleInput{
		ScheduleID:         scheduleId,
		DoctorDepartmentID: docDepId,
	}, nil
}
