package feature_test

import (
	"net/http"
	"strings"
	"testing"

	"go.laravel.com/laraveltest"

	"app/bootstrap"
	"app/identity"
	"app/support/apiproblems"
	"app/system"
	"app/tests"
	"app/tests/contract"
)

// Nothing listens on port 1, so every query fails.
const UNREACHABLE_DATABASE_URL = "postgres://nobody@127.0.0.1:1/fma_unreachable"

func TestHealthStatusMatchesContract(t *testing.T) {
	healthResponse := tests.New(t).Get(system.HEALTH_PATH).
		AssertStatus(http.StatusOK).
		AssertHeader("Content-Type", "application/json").
		AssertExactJSON(map[string]string{"status": "ok"})

	contract.AssertMatchesSchema(t, "HealthStatus", healthResponse.Body)
}

func TestHealthStatusIgnoresCredentials(t *testing.T) {
	tests.New(t).WithToken("not-a-valid-token").GetJSON(system.HEALTH_PATH).AssertStatus(http.StatusOK)
}

func TestHealthStatusAnswersWithoutDatabase(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"APP_ENV":           "testing",
		"CACHE_STORE":       "database",
		"DATABASE_URL":      UNREACHABLE_DATABASE_URL,
		"LOG_LEVEL":         "warning",
		"OTEL_SDK_DISABLED": "true",
	}))

	client.GetJSON(system.HEALTH_PATH).
		AssertStatus(http.StatusOK).
		AssertJSONPath("status", "ok")
}

// Load balancers and container health checks call the API by IP address.
func TestHealthStatusAnswersOnAnyHostInProduction(t *testing.T) {
	client := laraveltest.New(t, bootstrap.Options(), laraveltest.Env(map[string]string{
		"ACCESS_TOKEN_KEY":  createAccessTokenKey(t),
		"APP_ENV":           "production",
		"APP_DEBUG":         "false",
		"APP_KEY":           "base64:AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAA=",
		"APP_URL":           "https://api.example.test",
		"CACHE_STORE":       "memory",
		"LOG_LEVEL":         "critical",
		"OTEL_SDK_DISABLED": "true",
	}))

	client.GetJSON("http://10.0.0.7:8080" + system.HEALTH_PATH).AssertStatus(http.StatusOK)
	client.GetJSON("http://10.0.0.7:8080/v1/nope").AssertStatus(http.StatusBadRequest)
	client.GetJSON("https://api.example.test/v1/nope").AssertStatus(http.StatusNotFound)
}

func TestHealthStatusRejectsOtherMethods(t *testing.T) {
	problemResponse := tests.New(t).PostJSON(system.HEALTH_PATH, nil).
		AssertStatus(http.StatusMethodNotAllowed).
		AssertHeader("Content-Type", apiproblems.PROBLEM_MEDIA_TYPE).
		AssertJSONPath("code", "method_not_allowed")

	contract.AssertMatchesSchema(t, "ProblemDetails", problemResponse.Body)
}

func TestFrameworkHealthPageIsGone(t *testing.T) {
	tests.New(t).Get("/up").AssertStatus(http.StatusNotFound)
}

func createAccessTokenKey(t *testing.T) string {
	keyLine := tests.New(t).Command(identity.KEY_COMMAND_NAME).AssertSuccessful().Stdout

	return strings.TrimSpace(strings.TrimPrefix(keyLine, "ACCESS_TOKEN_KEY="))
}
