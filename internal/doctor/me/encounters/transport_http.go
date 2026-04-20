package encounters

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

// swagger:route POST /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/encounter DOCTOR.MyDepartments.Appointments.Encounters writeEncounter
//
// # Upsert the encounter note for this appointment
//
// Responses:
//
//	200:
func writeEncounterHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeWrite, kithelper.EmptyResponse, options...)
}

// swagger:route GET /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/encounter DOCTOR.MyDepartments.Appointments.Encounters getEncounter
//
// # Read the encounter note for this appointment
//
// Responses:
//
//	200: getEncounterResponse
func getEncounterHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeGet, kithttp.EncodeJSONResponse, options...)
}

func RegisterHTTPHandlers(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(writeEncounterHandler(eps.writeEncounter, options...))
	router.Methods(http.MethodPut).Path("").Handler(writeEncounterHandler(eps.writeEncounter, options...))
	router.Methods(http.MethodGet).Path("").Handler(getEncounterHandler(eps.getByAppointment, options...))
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

func decodeWrite(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptID, apptID, err := parsePathIDs(r)
	if err != nil {
		return nil, err
	}
	var input WriteEncounterInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()
	input.DoctorDepartmentID = docDeptID
	input.AppointmentID = apptID
	return input, nil
}

func decodeGet(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptID, apptID, err := parsePathIDs(r)
	if err != nil {
		return nil, err
	}
	return GetByAppointmentInput{DoctorDepartmentID: docDeptID, AppointmentID: apptID}, nil
}
