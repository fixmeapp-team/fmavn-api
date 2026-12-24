package identity

import (
	"net/http"

	"app/support/apiproblems"
)

// Problems of the contract. The first three can come from every protected endpoint.
var (
	errUnauthenticated = apiproblems.NewCodedProblem(http.StatusUnauthorized, "unauthenticated", "The access token is missing or invalid")
	errTokenExpired    = apiproblems.NewCodedProblem(http.StatusUnauthorized, "token_expired", "The access token has expired")
	errAccountDisabled = apiproblems.NewCodedProblem(http.StatusForbidden, "account_disabled", "This account is disabled. Contact support")

	errSessionEnded       = apiproblems.NewCodedProblem(http.StatusUnauthorized, "unauthenticated", "Your session has ended. Sign in again")
	errRefreshTokenReused = apiproblems.NewCodedProblem(http.StatusUnauthorized, "refresh_token_reused", "Your session was ended for your safety. Sign in again")

	errInvalidOtp          = apiproblems.NewCodedProblem(http.StatusUnprocessableEntity, "invalid_otp", "The code is not correct. Try again")
	errOtpExpired          = apiproblems.NewCodedProblem(http.StatusUnprocessableEntity, "otp_expired", "The code has expired. Request a new one")
	errOtpAttemptsExceeded = apiproblems.NewCodedProblem(http.StatusUnprocessableEntity, "otp_attempts_exceeded", "This code can no longer be used. Request a new one")
)
