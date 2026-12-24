package identity_test

import (
	"net/http"
	"net/http/httptest"
	"regexp"
	"slices"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/web"

	"app/bootstrap"
	"app/identity"
	"app/tests"
	"app/tests/contract"
)

func TestPublicEndpointsAreTheContracts(t *testing.T) {
	publicEndpoints := slices.Sorted(slices.Values(identity.PublicEndpoints))
	if contractOperations := contract.ListPublicOperations(t); !slices.Equal(publicEndpoints, contractOperations) {
		t.Errorf("public endpoints: %v\ncontract:         %v", publicEndpoints, contractOperations)
	}
}

// The framework serves stored files outside the API: public files to everyone,
// other files only with a signed link.
var fileRouteItems = []string{"/storage/{fallback...}", "/storage/private/local/{fallback...}"}

// Calls every registered route without a token, so a route that skips the
// check fails here, whatever module it is in.
func TestEveryOtherRouteNeedsToken(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	publicOperations := contract.ListPublicOperations(t)

	var protectedCount int
	for _, appRoute := range listRoutes(t, withCallerRoute) {
		if appRoute.URI == identity.UNKNOWN_PATH {
			client.GetJSON("/v1/nope").AssertStatus(http.StatusNotFound)
			continue
		}
		if slices.Contains(fileRouteItems, appRoute.URI) {
			continue
		}
		if len(appRoute.Methods) == 0 {
			t.Errorf("%s answers every method; register each method on its own", appRoute.URI)
		}
		for _, httpMethod := range appRoute.Methods {
			if httpMethod == http.MethodHead || slices.Contains(publicOperations, httpMethod+" "+appRoute.URI) {
				continue
			}
			protectedCount++
			t.Log(httpMethod, appRoute.URI)
			assertUnauthenticated(t, client.Do(httptest.NewRequest(httpMethod, fillPathParameters(appRoute.URI), nil)))
		}
	}
	if protectedCount == 0 {
		t.Error("no protected route was checked")
	}
}

func listRoutes(t testing.TB, testOptions ...laraveltest.Option) []web.Route {
	t.Helper()

	appOptions := bootstrap.Options()
	appOptions.Env = config.NewEnv(map[string]string{"APP_ENV": "testing", "CACHE_STORE": "memory", "QUEUE_CONNECTION": "sync"})
	for _, testOption := range testOptions {
		testOption.Install(t, &appOptions)
	}
	testApp, err := laravel.New(appOptions)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = testApp.Close() })

	return testApp.Routes()
}

// fillPathParameters turns /bookings/{booking} into /bookings/1.
func fillPathParameters(routePath string) string {
	return regexp.MustCompile(`\{[^}]+\}`).ReplaceAllString(routePath, "1")
}
