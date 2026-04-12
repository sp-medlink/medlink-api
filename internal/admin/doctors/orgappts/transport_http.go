package orgappts

import (
	"context"
	"net/http"
	"time"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// swagger:route GET /user/admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments/{appt_id} ADMIN.Organizations.Departments.Doctors.Appointments getAppointmentForAdmin
//
// # Get info on an appointment
//
// Responses:
//
//	200: getAppointmentResponseForAdmin
func getAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAppointment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments ADMIN.Organizations.Departments.Doctors.Appointments getManyAppointmentsForAdmin
//
// # Get all appointments of a doctor
//
// Responses:
//
//	200: getManyAppointmentsResponseForAdmin
func getManyAppointmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyAppointments,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route DELETE /user/admin/organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments/{appt_id} ADMIN.Organizations.Departments.Doctors.Appointments deleteAppointmentForAdmin
//
// # Delete an appointment
//
// Responses:
//
//	200:
func deleteAppointmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeDeleteAppointment,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("/{appt_id}").Handler(getAppointmentHandler(endpoints.getAppointment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyAppointmentsHandler(endpoints.getManyAppointments, options...))
	//router.Methods(http.MethodDelete).Path("/{appt_id}").Handler(deleteAppointmentHandler(endpoints.deleteAppointment, options...))
}

func decodeGetAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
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
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
		AppointmentID:      apptId,
	}, nil
}

func decodeGetManyAppointments(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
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
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
		DateFrom:           dateFrom,
		DateTo:             dateTo,
	}, nil
}

func decodeDeleteAppointment(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}

	_, err := uuid.Parse(orgId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err = uuid.Parse(deptId)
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

	return DeleteAppointmentInput{
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
		AppointmentID:      apptId,
	}, nil
}
