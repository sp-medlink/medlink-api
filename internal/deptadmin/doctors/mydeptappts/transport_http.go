package mydeptappts

import (
	"context"
	"net/http"
	"time"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/dept-admin/departments/{my_doc_dept_id}/doctors/{doc_dept_id}/appointments/{appt_id} DEPT-ADMIN.Departments.Doctors.Appointments getAppointmentForDeptAdmin
//
// # Get info on an appointment
//
// Responses:
//
//	200: getAppointmentResponseForDeptAdmin
func getAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/dept-admin/departments/{my_doc_dept_id}/doctors/{doc_dept_id}/appointments DEPT-ADMIN.Departments.Doctors.Appointments getManyAppointmentsForDeptAdmin
//
// # Get all appointments of a doctor
//
// Responses:
//
//	200: getManyAppointmentsResponseForDeptAdmin
func getManyAppointmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyAppointments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{appt_id}").Handler(getAppointmentHandler(endpoints.getAppointment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyAppointmentsHandler(endpoints.getManyAppointments, options...))
}

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	myDocDeptId, ok := mux.Vars(r)["my_doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (my_doc_dept_id)")
	}

	_, err := uuid.Parse(myDocDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err = uuid.Parse(docDeptId)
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
		MyDoctorDepartmentID: myDocDeptId,
		DoctorDepartmentID:   docDeptId,
		AppointmentID:        apptId,
	}, nil
}

func decodeGetManyAppointments(_ context.Context, r *http.Request) (interface{}, error) {
	myDocDeptId, ok := mux.Vars(r)["my_doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (my_doc_dept_id)")
	}

	_, err := uuid.Parse(myDocDeptId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDeptId, ok := mux.Vars(r)["doc_dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}

	_, err = uuid.Parse(docDeptId)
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
		MyDoctorDepartmentID: myDocDeptId,
		DoctorDepartmentID:   docDeptId,
		DateFrom:             dateFrom,
		DateTo:               dateTo,
	}, nil
}
