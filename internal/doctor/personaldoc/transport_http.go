package personaldoc

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
	"github.com/sp-medlink/medlink-api/pkg/kithelper"
)

// createDoctorHandler godoc
// @Summary Create doctor profile
// @Description Create a doctor profile for myself
// @Tags [DOCTORS] Personal Profile
// @Accept json
// @Produce json
// @Param request body CreateDoctorInput
// @Success 200 {object} CreateDoctorResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor [post]
func createDoctorHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeCreateDoctor,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// getDoctorHandler godoc
// @Summary Get doctor profile
// @Description Get my doctor profile
// @Tags [DOCTORS] Personal Profile
// @Produce json
// @Success 200 {object} GetDoctorResponse
// @Failure 400 {object} map[string]string
// @Router /user/me/doctor [get]
func getDoctorHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		kithelper.EmptyRequest,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("").Handler(createDoctorHandler(endpoints.createDoctor, options...))
	router.Methods(http.MethodGet).Path("").Handler(getDoctorHandler(endpoints.getDoctor, options...))
}

func decodeCreateDoctor(_ context.Context, r *http.Request) (interface{}, error) {
	var input CreateDoctorInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}
