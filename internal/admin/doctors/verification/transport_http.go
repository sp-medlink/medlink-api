package verification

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

// swagger:route GET /user/admin/doctors/verifications ADMIN.DoctorVerification getManyVerificationsForAdmin
//
// # List doctor verification requests, optionally filtered by status
//
// Responses:
//
//	200: getManyVerificationsResponseForAdmin
func getManyVerificationsHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetManyVerifications,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route GET /user/admin/doctors/verifications/{doctor_id} ADMIN.DoctorVerification getVerificationForAdmin
//
// # Get a doctor's verification details
//
// Responses:
//
//	200: VerificationInfoForAdmin
func getVerificationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeGetVerification,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger:route POST /user/admin/doctors/verifications/{doctor_id}/approve ADMIN.DoctorVerification approveVerificationForAdmin
//
// # Approve a doctor's verification
//
// Responses:
//
//	200:
func approveVerificationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeApproveVerification,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route POST /user/admin/doctors/verifications/{doctor_id}/reject ADMIN.DoctorVerification rejectVerificationForAdmin
//
// # Reject a doctor's verification
//
// Responses:
//
//	200:
func rejectVerificationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeRejectVerification,
		kithelper.EmptyResponse,
		options...,
	)
}

// swagger:route POST /user/admin/doctors/verifications/{doctor_id}/revoke ADMIN.DoctorVerification revokeVerificationForAdmin
//
// # Revoke a previously approved doctor's verification
//
// Responses:
//
//	200:
func revokeVerificationHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeRevokeVerification,
		kithelper.EmptyResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodGet).Path("").Handler(getManyVerificationsHandler(endpoints.getManyVerifications, options...))
	router.Methods(http.MethodGet).Path("/{doctor_id}").Handler(getVerificationHandler(endpoints.getVerification, options...))
	router.Methods(http.MethodPost).Path("/{doctor_id}/approve").Handler(approveVerificationHandler(endpoints.approveVerification, options...))
	router.Methods(http.MethodPost).Path("/{doctor_id}/reject").Handler(rejectVerificationHandler(endpoints.rejectVerification, options...))
	router.Methods(http.MethodPost).Path("/{doctor_id}/revoke").Handler(revokeVerificationHandler(endpoints.revokeVerification, options...))
}

func decodeGetManyVerifications(_ context.Context, r *http.Request) (interface{}, error) {
	return GetManyVerificationsInput{
		VerificationStatus: r.URL.Query().Get("verification_status"),
	}, nil
}

func decodeGetVerification(_ context.Context, r *http.Request) (interface{}, error) {
	doctorID, err := doctorIDFromPath(r)
	if err != nil {
		return nil, err
	}

	return GetVerificationInput{DoctorID: doctorID}, nil
}

func decodeApproveVerification(_ context.Context, r *http.Request) (interface{}, error) {
	doctorID, err := doctorIDFromPath(r)
	if err != nil {
		return nil, err
	}

	return ApproveVerificationInput{DoctorID: doctorID}, nil
}

func decodeRejectVerification(_ context.Context, r *http.Request) (interface{}, error) {
	doctorID, err := doctorIDFromPath(r)
	if err != nil {
		return nil, err
	}

	var input RejectVerificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorID = doctorID
	return input, nil
}

func decodeRevokeVerification(_ context.Context, r *http.Request) (interface{}, error) {
	doctorID, err := doctorIDFromPath(r)
	if err != nil {
		return nil, err
	}

	var input RevokeVerificationInput
	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	input.DoctorID = doctorID
	return input, nil
}

func doctorIDFromPath(r *http.Request) (string, error) {
	doctorID, ok := mux.Vars(r)["doctor_id"]
	if !ok {
		return "", herodot.ErrBadRequest.WithReason("Invalid path parameter (doctor_id)")
	}
	if _, err := uuid.Parse(doctorID); err != nil {
		return "", herodot.ErrBadRequest.WithReason(err.Error())
	}
	return doctorID, nil
}
