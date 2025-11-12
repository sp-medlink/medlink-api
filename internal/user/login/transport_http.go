package login

import (
	"context"
	"encoding/json"
	"net/http"

	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/signup").Handler(kithttp.NewServer(
		endpoints.signUp,
		decodeSignUp,
		kithttp.EncodeJSONResponse,
		options...,
	))

	router.Methods(http.MethodPost).Path("/login").Handler(kithttp.NewServer(
		endpoints.signIn,
		decodeSignIn,
		kithttp.EncodeJSONResponse,
		options...,
	))
}

func decodeSignUp(_ context.Context, r *http.Request) (interface{}, error) {
	var input SignUpInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}

func decodeSignIn(_ context.Context, r *http.Request) (interface{}, error) {
	var input SignInInput

	if err := json.NewDecoder(r.Body).Decode(&input); err != nil {
		return nil, herodot.ErrBadRequest.WithReason("Invalid request body")
	}
	defer r.Body.Close()

	return input, nil
}
