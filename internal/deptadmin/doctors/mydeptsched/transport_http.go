package mydeptsched

import (
	"context"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/google/uuid"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger:route GET /user/dept-admin/departments/{dept_id}/doctors/{doc_dept_id}/schedule DEPT-ADMIN.Departments.Doctors.Schedule getManyScheduleForDeptAdmin
//
// # Get schedule of a doctor in a department
//
// Responses:
//
//	200: getManyScheduleResponseForDeptAdmin
func getManyScheduleHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManySchedule,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getManyScheduleHandler(endpoints.getManySchedule, options...))
}

func decodeGetManySchedule(_ context.Context, r *http.Request) (interface{}, error) {
	deptId, ok := mux.Vars(r)["dept_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid path parameter (dept_id)")
	}

	_, err := uuid.Parse(deptId)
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

	return GetManyScheduleInput{
		DepartmentID:       deptId,
		DoctorDepartmentID: docDeptId,
	}, nil
}
