package docdepmgmt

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

// createDoctorDepartmentHandler godoc
// @Summary Assign myself (doctor) to a department
// @Description Assign myself (doctor) to a department
// @Tags [DOCTORS] Doctors-Departments Management
// @Accept json
// @Produce json
// @Param request body CreateDoctorDepartmentInput
// @Success 200 {object} CreateDoctorDepartmentResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments [post]
func createDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getDoctorDepartmentHandler godoc
// @Summary Get info on a department
// @Description Get info on a department I'm (doctor) assigned to
// @Tags [DOCTORS] Doctors-Departments Management
// @Produce json
// @Success 200 {object} GetDoctorDepartmentResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments/{doc_dep_id} [get]
func getDoctorDepartmentHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetDoctorDepartment,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getManyDoctorsDepartmentsHandler godoc
// @Summary Get all departments
// @Description Get all departments I'm (doctor) assigned to
// @Tags [DOCTORS] Doctors-Departments Management
// @Produce json
// @Success 200 {object} GetManyDoctorsDepartmentsResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor/departments [get]
func getManyDoctorsDepartmentsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDoctorDepartmentHandler(endpoints.createDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("/{id}").Handler(getDoctorDepartmentHandler(endpoints.getDoctorDepartment, options...))
	router.Methods(http.MethodGet).Path("").Handler(getManyDoctorsDepartmentsHandler(endpoints.getManyDoctorsDepartments, options...))
}

func decodeCreateDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateDoctorDepartmentInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeGetDoctorDepartment(_ context.Context, r *http.Request) (interface{}, error) {
	docDepId, ok := mux.Vars(r)["id"]
	if !ok {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request path parameter")
	}

	_, err := uuid.Parse(docDepId)
	if err != nil {
		return nil, herodot.ErrBadRequest.WithReason(err.Error())
	}

	return GetDoctorDepartmentInput{DoctorDepartmentID: docDepId}, nil
}
