package docschedule

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule USER.Organizations.Departments.Doctors.Schedule getManyDoctorsSchedule
//
// # Get schedule of a doctor
//
// Responses:
//
//	200: getManyDoctorsScheduleResponse
func getManyDoctorsScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyDoctorsSchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /organizations/{org_id}/departments/{dept_id}/doctors/{doc_dept_id}/schedule/available-slots USER.Organizations.Departments.Doctors.Schedule getAvailableSlots
//
// # Compute free appointment slots for a doctor over a date range.
// Query params: date_from, date_to (YYYY-MM-DD, both required, max 31d).
//
// Responses:
//
//	200: getAvailableSlotsResponse
func getAvailableSlotsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetAvailableSlots,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsScheduleHandler(endpoints.getManyDoctorsSchedule, options...))
	router.Methods(http.MethodGet).Path("/available-slots").Handler(getAvailableSlotsHandler(endpoints.getAvailableSlots, options...))
}

func decodeGetManyDoctorsSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, deptId, docDeptId, err := parseScopeVars(r)
	if err != nil {
		return nil, err
	}
	return GetManyDoctorsScheduleInput{
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
	}, nil
}

func decodeGetAvailableSlots(_ context.Context, r *http.Request) (interface{}, error) {
	orgId, deptId, docDeptId, err := parseScopeVars(r)
	if err != nil {
		return nil, err
	}

	q := r.URL.Query()
	dateFrom := q.Get("date_from")
	dateTo := q.Get("date_to")
	if dateFrom == "" || dateTo == "" {
		return nil, herodot.ErrBadRequest.WithReason("Missing query param (date_from or date_to)")
	}

	return GetAvailableSlotsInput{
		OrganizationID:     orgId,
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
		DateFrom:           dateFrom,
		DateTo:             dateTo,
	}, nil
}

// parseScopeVars extracts the three path ids all schedule endpoints
// share. Bubbling errors here keeps the per-endpoint decoders small.
func parseScopeVars(r *http.Request) (orgId, deptId, docDeptId string, err error) {
	orgId, ok := mux.Vars(r)["org_id"]
	if !ok {
		return "", "", "", herodot.ErrBadRequest.WithReason("Invalid path parameter (org_id)")
	}
	if _, err := uuid.Parse(orgId); err != nil {
		return "", "", "", herodot.ErrBadRequest.WithReason(err.Error())
	}

	deptId, ok = mux.Vars(r)["dept_id"]
	if !ok {
		return "", "", "", herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}
	if _, err := uuid.Parse(deptId); err != nil {
		return "", "", "", herodot.ErrBadRequest.WithReason(err.Error())
	}

	docDeptId, ok = mux.Vars(r)["doc_dept_id"]
	if !ok {
		return "", "", "", herodot.ErrBadRequest.WithReason("Invalid path parameter (doc_dept_id)")
	}
	if _, err := uuid.Parse(docDeptId); err != nil {
		return "", "", "", herodot.ErrBadRequest.WithReason(err.Error())
	}
	return orgId, deptId, docDeptId, nil
}
