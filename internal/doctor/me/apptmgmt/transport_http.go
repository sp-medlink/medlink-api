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

// swagger:route PATCH /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/status DOCTOR.MyDepartments.Appointments setAppointmentOnScheduleStatus
//
// # Toggle the on-schedule flag (doctor accepts/declines an off-schedule request)
//
// Responses:
//
//	200:
func setAppointmentOnScheduleStatusHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetAppointmentOnScheduleStatus,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route PATCH /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/lifecycle DOCTOR.MyDepartments.Appointments setAppointmentLifecycle
//
// # Move the appointment through the lifecycle — confirm / start / complete / cancel / no-show.
// Body: { status, cancellation_reason }. Transition legality is enforced server-side.
//
// Responses:
//
//	200:
func setAppointmentLifecycleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSetAppointmentLifecycle,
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
	router.Methods(http.MethodPatch).Path("/{appt_id}/status").Handler(setAppointmentOnScheduleStatusHandler(endpoints.setAppointmentOnScheduleStatus, options...))
	router.Methods(http.MethodPatch).Path("/{appt_id}/lifecycle").Handler(setAppointmentLifecycleHandler(endpoints.setAppointmentStatus, options...))
	router.Methods(http.MethodGet).Path("/{appt_id}/vc").Handler(getVCTokenHandler(endpoints.getVCToken, options...))
}

var (
	ErrInvalidDocDeptId = herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	ErrInvalidApptId    = herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
)

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, ErrInvalidDocDeptId
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptId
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
		return nil, ErrInvalidDocDeptId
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

func decodeSetAppointmentOnScheduleStatus(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, ErrInvalidDocDeptId
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptId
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

func decodeSetAppointmentLifecycle(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, ErrInvalidDocDeptId
	}
	if _, err := uuid.Parse(docDeptId); err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptId
	}
	if _, err := uuid.Parse(apptId); err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	var input SetAppointmentStatusInput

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
		return nil, ErrInvalidDocDeptId
	}

	_, err := uuid.Parse(docDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	apptId, ok := mux.Vars(r)["appt_id"]
	if !ok {
		return nil, ErrInvalidApptId
	}

	_, err = uuid.Parse(apptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetVCTokenInput{DoctorDepartmentID: docDeptId, AppointmentID: apptId}, nil
}
