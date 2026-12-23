package feature_test

import (
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/support/apiproblems"
	"app/tests"
	"app/tests/contract"
)

const HEALTH_PATH = "/v1/health"

// Nothing listens on port 1, so every query fails.
const UNREACHABLE_DATABASE_URL = "postgres://nobody@127.0.0.1:1/fma_unreachable"

func TestHealthStatusMatchesContract(t *testing.T) {
	healthResponse := tests.New(t).Get(HEALTH_PATH).
		AssertStatus(http.StatusOK).
		AssertHeader("Content-Type", "application/json").
		AssertExactJSON(map[string]string{"status": "ok"})

	contract.AssertMatchesSchema(t, "HealthStatus", healthResponse.Body)
}

func TestHealthStatusIgnoresCredentials(t *testing.T) {
	tests.New(t).WithToken("not-a-valid-token").GetJSON(HEALTH_PATH).AssertStatus(http.StatusOK)
}

func TestHealthStatusAnswersWithoutDatabase(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":           "testing",
		"CACHE_STORE":       "database",
		"DATABASE_URL":      UNREACHABLE_DATABASE_URL,
		"LOG_LEVEL":         "warning",
		"OTEL_SDK_DISABLED": "true",
	}))

	client.GetJSON(HEALTH_PATH).
		AssertStatus(http.StatusOK).
		AssertJSONPath("status", "ok")
}

func TestHealthStatusRejectsOtherMethods(t *testing.T) {
	problemResponse := tests.New(t).PostJSON(HEALTH_PATH, nil).
		AssertStatus(http.StatusMethodNotAllowed).
		AssertHeader("Content-Type", apiproblems.PROBLEM_MEDIA_TYPE).
		AssertJSONPath("code", "method_not_allowed")

	contract.AssertMatchesSchema(t, "ProblemDetails", problemResponse.Body)
}

func TestFrameworkHealthPageIsGone(t *testing.T) {
	tests.New(t).Get("/up").AssertStatus(http.StatusNotFound)
}
