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

// swagger-ui:route GET /organizations/{org_id}/departments/{dep_id}/doctors/{doc_dep_id}/schedule USERS.DoctorSchedule getManyDoctorsSchedule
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

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsScheduleHandler(endpoints.getManyDoctorsSchedule, options...))
}

func decodeGetManyDoctorsSchedule(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["doc_dep_id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetManyDoctorsScheduleInput{DoctorDepartmentID: docDepId}, nil
}
