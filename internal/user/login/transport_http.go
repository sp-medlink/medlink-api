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

// Register godoc
// @Summary Register a new user
// @Description Creates a new user account in the system
// @Tags [USERS] Sign Up & Sign In
// @Accept json
// @Produce json
// @Param request body SignUpInput true "User registration data"
// @Success 200 {object} SignUpResponse
// @Failure 400 {object} map[string]string
// @Router /user/signup [post]
func signupHandler(endpoint endpoint.Endpoint, options ...kithttp.ServerOption) http.Handler {
	return kithttp.NewServer(
		endpoint,
		decodeSignUp,
		kithttp.EncodeJSONResponse,
		options...,
	)
}

// SignIn godoc
// @Summary Authenticate user
// @Description Logs in a user and returns a JWT token
// @Tags [USERS] Sign Up & Sign In
// @Accept json
// @Produce json
// @Param request body SignInInput true "Login credentials"
// @Success 200 {object} SignInResponse
// @Failure 400 {object} map[string]string
// @Router /user/login [post]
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
