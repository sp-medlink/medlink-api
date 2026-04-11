package mysched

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

// swagger:route POST /user/doctor/departments/{doc_dept_id}/schedule DOCTOR.MyDepartments.Schedule createSchedule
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

// swagger:route GET /user/doctor/departments/{doc_dept_id}/schedule DOCTOR.MyDepartments.Schedule getManySchedule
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

// swagger:route PUT /user/doctor/departments/{doc_dept_id}/schedule/{schedule_id} DOCTOR.MyDepartments.Schedule updateSchedule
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

// swagger:route DELETE /user/doctor/departments/{doc_dept_id}/schedule/{schedule_id} DOCTOR.MyDepartments.Schedule deleteSchedule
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

// swagger:route PATCH /user/doctor/departments/{doc_dept_id}/schedule/{schedule_id}/status DOCTOR.MyDepartments.Schedule setScheduleActiveStatus
//
// # Set status of a schedule instance - Active/Inactive
//
// Responses:
//
//	200:
func setScheduleActiveStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetScheduleActiveStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createScheduleHandler(endpoints.createSchedule, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyScheduleHandler(endpoints.getManySchedule, options...))
	router.Methods(http.MethodPut).Path("/{schedule_id}").Handler(updateScheduleHandler(endpoints.updateSchedule, options...))
	router.Methods(http.MethodDelete).Path("/{schedule_id}").Handler(deleteScheduleHandler(endpoints.deleteSchedule, options...))
	router.Methods(http.MethodPatch).Path("/{schedule_id}/status").Handler(setScheduleActiveStatusHandler(endpoints.setScheduleStatus, options...))
}

func decodeCreateDoctorSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input CreateScheduleInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId

	return input, nil
}

func decodeGetManySchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyScheduleInput{DoctorDepartmentID: docDeptId}, nil
}

func decodeUpdateSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	scheduleId, ok := mux.Vars(r)["schedule_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (schedule_id)")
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

	input.DoctorDepartmentID = docDeptId
	input.ScheduleID = scheduleId

	return input, nil
}

func decodeDeleteSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	scheduleId, ok := mux.Vars(r)["schedule_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (schedule_id)")
	}

	_, err = uuid.Parse(scheduleId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return DeleteScheduleInput{
		ScheduleID:         scheduleId,
		DoctorDepartmentID: docDeptId,
	}, nil
}

func decodeSetScheduleActiveStatus(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	scheduleId, ok := mux.Vars(r)["schedule_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (schedule_id)")
	}

	_, err = uuid.Parse(scheduleId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetScheduleActiveStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId
	input.ScheduleID = scheduleId

	return input, nil
}
