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

// createDoctorScheduleHandler godoc
// @Summary Create schedule for myself (doctor)
// @Description Create schedule for myself (doctor) in [this] department
// @Tags [DOCTORS] Schedule
// @Accept json
// @Produce json
// @Param weekday body int true "Weekday"
// @Param start_time body string true "StartTime"
// @Param end_time body string true "EndTime"
// @Success 200 {object} CreateDoctorScheduleResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments/{doc_dep_id}/schedule [post]
func createDoctorScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorSchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getManyDoctorsScheduleHandler godoc
// @Summary Get my (doctor) schedule
// @Description Get my (doctor) schedule in [this] department
// @Tags [DOCTORS] Schedule
// @Produce json
// @Success 200 {object} GetManyDoctorsScheduleResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments/{doc_dep_id}/schedule [get]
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
