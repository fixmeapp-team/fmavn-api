package feature_test

import (
	"net/http"
	"testing"

	"app/support/apiproblems"
	"app/tests"
)

func TestUnknownApiPathReturnsProblem(t *testing.T) {
	client := tests.New(t)

	client.GetJSON("/v1/nope").
		AssertStatus(http.StatusNotFound).
		AssertHeader("Content-Type", apiproblems.PROBLEM_MEDIA_TYPE).
		AssertJSONPath("type", "/problems/not_found").
		AssertJSONPath("title", "Not Found").
		AssertJSONPath("status", http.StatusNotFound).
		AssertJSONPath("code", "not_found").
		AssertJSONPath("detail", "Not Found")
}

func TestPathOutsideApiReturnsProblem(t *testing.T) {
	client := tests.New(t)

	client.Get("/").
		AssertStatus(http.StatusNotFound).
		AssertHeader("Content-Type", apiproblems.PROBLEM_MEDIA_TYPE).
		AssertJSONPath("code", "not_found")
}

func TestStarterRoutesAreGone(t *testing.T) {
	client := tests.New(t)

	for _, starterPath := range []string{"/api/version", "/v1/version", "/broadcasting/auth"} {
		client.GetJSON(starterPath).AssertStatus(http.StatusNotFound)
	}
}
