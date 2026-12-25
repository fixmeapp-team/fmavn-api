package identity

import (
	"slices"

	"go.laravel.com/web"
)

// publicEndpoints lists the endpoints that work without an access token, as
// method and path. It must match the contract's operations with `security: []`;
// public_endpoints_test.go checks that.
var publicEndpoints = []string{
	"GET /v1/health",
	"GET /v1/languages",
	"POST /v1/auth/otp",
	"POST /v1/auth/otp/verify",
	"POST /v1/auth/token/refresh",
	"GET /v1/provinces",
	"GET /v1/provinces/{province_code}/wards",
	"GET /v1/services",
	"GET /v1/services/{service_id}",
	"POST /v1/services/{service_id}/price",
}

// UNKNOWN_PATH is the framework's route for API paths that do not exist. They
// answer 404 to everyone.
const UNKNOWN_PATH = "/v1/{fallback...}"

func isPublicEndpoint(matchedRoute web.Route) bool {
	if matchedRoute.URI == UNKNOWN_PATH {
		return true
	}

	return len(matchedRoute.Methods) > 0 && !slices.ContainsFunc(matchedRoute.Methods, func(httpMethod string) bool {
		// The framework answers HEAD on every GET route.
		return httpMethod != "HEAD" && !slices.Contains(publicEndpoints, httpMethod+" "+matchedRoute.URI)
	})
}
