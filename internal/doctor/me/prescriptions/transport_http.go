package prescriptions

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

// swagger:route POST /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/prescriptions DOCTOR.MyDepartments.Appointments.Prescriptions createPrescription
//
// # Issue a prescription tied to this appointment
//
// Responses:
//
//	200: createPrescriptionResponse
func createHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeCreate, kithttp.EncodeJSONResponse, options...)
}

// swagger:route GET /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/prescriptions DOCTOR.MyDepartments.Appointments.Prescriptions getManyPrescriptions
//
// # List prescriptions tied to this appointment
//
// Responses:
//
//	200: getManyPrescriptionsResponse
func listHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeList, kithttp.EncodeJSONResponse, options...)
}

// swagger:route DELETE /user/doctor/departments/{doc_dept_id}/appointments/{appt_id}/prescriptions/{prescription_id} DOCTOR.MyDepartments.Appointments.Prescriptions deletePrescription
//
// # Delete a prescription
//
// Responses:
//
//	200:
func deleteHandler(ep endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(ep, decodeDelete, kithelper.EmptyResponse, options...)
}

func RegisterHTTPHandlers(router *mux.Router, eps endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createHandler(eps.createPrescription, options...))
	router.Methods(http.MethodGet).Path("").Handler(listHandler(eps.getManyByAppointment, options...))
	router.Methods(http.MethodDelete).Path("/{prescription_id}").Handler(deleteHandler(eps.deletePrescription, options...))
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

func decodeCreate(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptID, apptID, err := parsePathIDs(r)
	if err != nil {
		return nil, err
	}
	var input CreateInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()
	input.DoctorDepartmentID = docDeptID
	input.AppointmentID = apptID
	return input, nil
}

func decodeList(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptID, apptID, err := parsePathIDs(r)
	if err != nil {
		return nil, err
	}
	return GetByApptInput{DoctorDepartmentID: docDeptID, AppointmentID: apptID}, nil
}

func decodeDelete(_ context.Context, r *http.Request) (interface{}, error) {
	docDeptID, apptID, err := parsePathIDs(r)
	if err != nil {
		return nil, err
	}
	prescID, ok := mux.Vars(r)["prescription_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (prescription_id)")
	}
	if _, e := uuid.Parse(prescID); e != nil {
		return nil, herodot.ErrBadRequest.WithReason(e.Error())
	}
	return DeleteInput{
		DoctorDepartmentID: docDeptID,
		AppointmentID:      apptID,
		PrescriptionID:     prescID,
	}, nil
}
