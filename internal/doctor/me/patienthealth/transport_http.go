package patienthealth

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/patient-health DOCTOR.MyDepartments.Appointments.PatientHealth getPatientHealth
//
// # Read the patient's health profile for this appointment
//
// Responses:
//
//	200: getPatientHealthResponse
func getPatientHealthHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeGet, kithttp.EncodeJSONResponse, options...)
}

func RegisterHTTPHandlers(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getPatientHealthHandler(eps.getByAppointment, options...))
}

func decodeGet(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptID, apptID, err := parsePathIDs(r)
	if err != nil {
		return nil, err
	}
	return GetByAppointmentInput{DoctorDepartmentID: docDeptID, AppointmentID: apptID}, nil
}

func parsePathIDs(r *http.Request) (docDeptID, apptID string, err error) {
	if v, ok := mux.Vars(r)["doc_dept_id"]; !ok {
		return "", "", herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	} else {
		if _, e := uuid.Parse(v); e != nil {
			return "", "", herodot.ErrBadRequest.WithReason(e.Error())
		}
		docDeptID = v
	}
	if v, ok := mux.Vars(r)["appt_id"]; !ok {
		return "", "", herodot.ErrBadRequest.WithReason("Invalid path parameter (appt_id)")
	} else {
		if _, e := uuid.Parse(v); e != nil {
			return "", "", herodot.ErrBadRequest.WithReason(e.Error())
		}
		apptID = v
	}
	return docDeptID, apptID, nil
}
