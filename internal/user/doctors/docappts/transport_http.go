package docappts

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

// swagger:route GET /organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/appointments USER.Organizations.Departments.Doctors.Appointments getDoctorAppointmentsFromToday
//
// # Get all appointments of a doctor from today
//
// Responses:
//
//	200: getDoctorAppointmentsFromTodayResponse
func getDoctorAppointmentsFromTodayHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorAppointmentsFromToday,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getDoctorAppointmentsFromTodayHandler(endpoints.getDoctorAppointmentsFromToday, options...))
}

func decodeGetDoctorAppointmentsFromToday(_ context.Context, r *http.Request) (interface{}, error) {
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

	return GetDoctorAppointmentsFromTodayInput{
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
		DateFrom:           dateFrom,
		DateTo:             dateTo,
	}, nil
}
