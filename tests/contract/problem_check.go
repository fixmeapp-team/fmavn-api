package contract

import (
	"testing"

	"go.laravel.com/webtest"
)

// AssertProblem fails the test when the answer is not a problem of the contract
// with this status and code.
func AssertProblem(t testing.TB, problemResponse *webtest.Response, httpStatus int, problemCode string) {
	t.Helper()

	problemResponse.
		AssertStatus(httpStatus).
		AssertHeader("Content-Type", "application/problem+json").
		AssertJSONPath("code", problemCode)
	AssertMatchesSchema(t, "ProblemDetails", problemResponse.Body)
}

// AssertFieldProblem fails the test when the answer does not name this field
// first, with this code.
func AssertFieldProblem(t testing.TB, problemResponse *webtest.Response, fieldName string, fieldCode string) {
	t.Helper()

	AssertProblem(t, problemResponse, 422, "validation_failed")
	problemResponse.AssertJSONPath("errors.0.field", fieldName).AssertJSONPath("errors.0.code", fieldCode)
}
