package identity

import (
	"net/http"

	"app/support/apiproblems"
)

// Problems of the contract that every protected endpoint can return.
var (
	errUnauthenticated = apiproblems.NewCodedProblem(http.StatusUnauthorized, "unauthenticated", "The access token is missing or invalid")
	errTokenExpired    = apiproblems.NewCodedProblem(http.StatusUnauthorized, "token_expired", "The access token has expired")
	errAccountDisabled = apiproblems.NewCodedProblem(http.StatusForbidden, "account_disabled", "This account is disabled. Contact support")
)
