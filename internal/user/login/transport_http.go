package login

import (
	"context"
	"encoding/json"
	"net/http"

	"github.com/go-kit/kit/endpoint"
	kithttp "github.com/go-kit/kit/transport/http"
	"github.com/gorilla/mux"
	"github.com/ory/herodot"
)

// swagger-ui:route POST /user/signup USERS.Authorization signup
//
// # Register a new user profile
//
// Responses:
//
//	200: signUpResponse
func signupHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSignUp,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// swagger-ui:route POST /user/login USERS.Authorization login
//
// # Log in to user profile
//
// Responses:
//
//	200: signInResponse
func loginHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSignIn,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

func RegisterHTTPHandlers(router *mux.Router, endpoints endpoints, options ...kithttp.ServerOption) {
	router.Methods(http.MethodPost).Path("/signup").Handler(signupHandler(endpoints.signUp, options...))
	router.Methods(http.MethodPost).Path("/login").Handler(loginHandler(endpoints.signIn, options...))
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
