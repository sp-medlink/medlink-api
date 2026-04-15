package apptmgmt

import (
	"context"
	"encoding/json"
	"net/http"
	"time"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/doctor/departments/{doc_dept_id}/appointments/{appt_id} DOCTOR.MyDepartments.Appointments getAppointment
//
// # Get info on an appointment
//
// Responses:
//
//	200: getAppointmentResponseForDoctor
func getAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/departments/{doc_dept_id}/appointments DOCTOR.MyDepartments.Appointments getManyAppointments
//
// # Get all my appointments
//
// Responses:
//
//	200: getManyAppointmentsResponseForDoctor
func getManyAppointmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyAppointments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route PATCH /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/status DOCTOR.MyDepartments.Appointments setAppointmentStatus
//
// # Set appointment status to - On Schedule/Cancelled
//
// Responses:
//
//	200:
func setAppointmentStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetAppointmentStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route GET /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/vc DOCTOR.MyDepartments.Appointments getVCToken
//
// # Get video call token for an appointment
//
// Responses:
//
//	200: getVCTokenResponseForDoctor
func getVCTokenHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetVCToken,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{appt_id}").Handler(getAppointmentHandler(endpoints.getAppointment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyAppointmentsHandler(endpoints.getManyAppointments, options...))
	router.Methods(http.MethodPatch).Path("/{appt_id}/status").Handler(setAppointmentStatusHandler(endpoints.setAppointmentOnScheduleStatus, options...))
	router.Methods(http.MethodGet).Path("/{appt_id}/vc").Handler(getVCTokenHandler(endpoints.getVCToken, options...))
}

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
	}

	_, err = uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetAppointmentInput{
		DoctorDepartmentID: docDeptId,
		AppointmentID:      apptId,
	}, nil
}

func decodeGetManyAppointments(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	dateFrom := r.URL.Query().Get("date_from")
	dateTo := r.URL.Query().Get("date_to")

	_, err = time.Parse("2006-01-02", dateFrom)
	if err != nil && dateFrom != "" {
		return nil, herodot.ErrBadRequest.WithReason("Invalid query parameter (date_from)")
	}
	_, err = time.Parse("2006-01-02", dateTo)
	if err != nil && dateTo != "" {
		return nil, herodot.ErrBadRequest.WithReason("Invalid query parameter (date_to)")
	}

	return GetManyAppointmentsInput{
		DoctorDepartmentID: docDeptId,
		DateFrom:           dateFrom,
		DateTo:             dateTo,
	}, nil
}

func decodeSetAppointmentStatus(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
	}

	_, err = uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetAppointmentOnScheduleStatusInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorDepartmentID = docDeptId
	input.AppointmentID = apptId

	return input, nil
}

func decodeGetVCToken(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
	}

	_, err = uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetAppointmentInput{DoctorDepartmentID: docDeptId, AppointmentID: apptId}, nil
}
