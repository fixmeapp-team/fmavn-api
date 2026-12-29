package system_test

import (
	"net/http"
	"slices"
	"strconv"
	"strings"
	"testing"

	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/system"
	"app/tests"
)

const (
	CUSTOMER_ORIGIN = "https://app.example.com"
	PARTNER_ORIGIN  = "https://partners.example.com:8443"
	CODE_PATH       = "/v1/auth/otp"
)

func TestWebOriginSettings(t *testing.T) {
	settingCases := map[string]struct {
		settingValue    string
		expectedOrigins []string
		isRefused       bool
	}{
		"empty":           {"", nil, false},
		"one":             {CUSTOMER_ORIGIN, []string{CUSTOMER_ORIGIN}, false},
		"several":         {CUSTOMER_ORIGIN + "," + PARTNER_ORIGIN, []string{CUSTOMER_ORIGIN, PARTNER_ORIGIN}, false},
		"everyone":        {"*", nil, true},
		"wildcard":        {"https://*.example.com", nil, true},
		"slash at end":    {CUSTOMER_ORIGIN + "/", nil, true},
		"without scheme":  {"app.example.com", nil, true},
		"other scheme":    {"ftp://app.example.com", nil, true},
		"capital letters": {"https://App.example.com", nil, true},
		"one is wrong":    {CUSTOMER_ORIGIN + ",null", nil, true},
	}
	for caseName, settingCase := range settingCases {
		t.Run(caseName, func(t *testing.T) {
			webOrigins, err := system.LoadWebOrigins(config.NewEnv(map[string]string{"WEB_ORIGINS": settingCase.settingValue}))
			if (err != nil) != settingCase.isRefused {
				t.Fatalf("got error %v", err)
			}
			if !slices.Equal(webOrigins, settingCase.expectedOrigins) {
				t.Errorf("got %q", webOrigins)
			}
		})
	}
}

func TestPreflightFromWebApp(t *testing.T) {
	client := newClient(t)
	// The last one needs an access token, which a browser never sends here.
	for requestPath, httpMethod := range map[string]string{CODE_PATH: "POST", "/v1/me": "DELETE"} {
		preflightAnswer := askPermission(t, client, CUSTOMER_ORIGIN, requestPath, httpMethod)
		if preflightAnswer.Status != http.StatusNoContent && preflightAnswer.Status != http.StatusOK {
			t.Errorf("%s: got status %d", requestPath, preflightAnswer.Status)
		}
		assertAllowed(t, preflightAnswer, CUSTOMER_ORIGIN)
		preflightAnswer.AssertHeader("Access-Control-Allow-Methods", httpMethod)
		allowedHeaders := strings.ToLower(preflightAnswer.Header.Get("Access-Control-Allow-Headers"))
		for _, headerName := range []string{"accept-language", "authorization", "content-type", "idempotency-key"} {
			if !strings.Contains(allowedHeaders, headerName) {
				t.Errorf("%s: %s is not allowed: %q", requestPath, headerName, allowedHeaders)
			}
		}
	}
}

func TestOtherWebsitesGetNoPermission(t *testing.T) {
	client := newClient(t)
	for _, otherOrigin := range []string{
		"https://evil.example",
		"http://app.example.com",
		"https://app.example.com:8443",
		"https://partners.example.com",
		"https://app.example.com.evil.example",
		"https://evil-app.example.com",
		"null",
	} {
		assertNotAllowed(t, askPermission(t, client, otherOrigin, CODE_PATH, "POST"))
		assertNotAllowed(t, client.WithHeader("Origin", otherOrigin).GetJSON("/v1/provinces").AssertStatus(http.StatusOK))
	}
}

func TestWithoutSettingNoWebsiteGetsPermission(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"WEB_ORIGINS": ""}))
	assertNotAllowed(t, askPermission(t, client, CUSTOMER_ORIGIN, CODE_PATH, "POST"))
	assertNotAllowed(t, client.WithHeader("Origin", CUSTOMER_ORIGIN).GetJSON("/v1/provinces").AssertStatus(http.StatusOK))
}

func TestEveryAnswerIsReadableForWebApp(t *testing.T) {
	client := newClient(t)
	browserClient := client.WithHeader("Origin", CUSTOMER_ORIGIN)
	signInBody := map[string]any{"phone_number": "+84901234567", "app": "customer"}

	assertAllowed(t, browserClient.PostJSON(CODE_PATH, signInBody).AssertStatus(http.StatusAccepted), CUSTOMER_ORIGIN)

	limitedAnswer := browserClient.PostJSON(CODE_PATH, signInBody).AssertStatus(http.StatusTooManyRequests)
	assertAllowed(t, limitedAnswer, CUSTOMER_ORIGIN)
	if _, err := strconv.Atoi(limitedAnswer.Header.Get("Retry-After")); err != nil {
		t.Errorf("Retry-After: %v", err)
	}
	if exposedHeaders := limitedAnswer.Header.Get("Access-Control-Expose-Headers"); !strings.Contains(exposedHeaders, "Retry-After") || !strings.Contains(exposedHeaders, "Date") {
		t.Errorf("exposed headers: %q", exposedHeaders)
	}

	signInBody["code"] = "000000"
	signInBody["phone_number"] = "+84901234568"
	assertAllowed(t, browserClient.PostJSON(CODE_PATH+"/verify", signInBody).AssertStatus(http.StatusUnprocessableEntity), CUSTOMER_ORIGIN)
	assertAllowed(t, browserClient.PostJSON(CODE_PATH, map[string]any{"phone_number": "1", "app": "customer"}).AssertStatus(http.StatusBadRequest), CUSTOMER_ORIGIN)
	assertAllowed(t, browserClient.GetJSON("/v1/me").AssertStatus(http.StatusUnauthorized), CUSTOMER_ORIGIN)
	assertAllowed(t, browserClient.GetJSON("/v1/nope").AssertStatus(http.StatusNotFound), CUSTOMER_ORIGIN)

	if _, err := db.Exec(client.Context(), "alter table geo.provinces rename to missing_provinces"); err != nil {
		t.Fatal(err)
	}
	assertAllowed(t, browserClient.GetJSON("/v1/provinces").AssertStatus(http.StatusInternalServerError), CUSTOMER_ORIGIN)
}

func TestEachWebAppGetsItsOwnAddress(t *testing.T) {
	client := newClient(t)
	for _, webOrigin := range []string{CUSTOMER_ORIGIN, PARTNER_ORIGIN} {
		provinceAnswer := client.WithHeader("Origin", webOrigin).GetJSON("/v1/provinces").AssertStatus(http.StatusOK)
		assertAllowed(t, provinceAnswer, webOrigin)
		if !strings.Contains(strings.Join(provinceAnswer.Header.Values("Vary"), ","), "Origin") {
			t.Errorf("Vary: %q", provinceAnswer.Header.Values("Vary"))
		}
	}
}

func TestCallsWithoutOriginWorkAsBefore(t *testing.T) {
	assertNotAllowed(t, newClient(t).GetJSON("/v1/provinces").AssertStatus(http.StatusOK))
}

func TestPreflightsDoNotCountAgainstLimits(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"WEB_ORIGINS": CUSTOMER_ORIGIN, "OTP_REQUESTS_PER_IP": "1"}))
	for range 5 {
		assertAllowed(t, askPermission(t, client, CUSTOMER_ORIGIN, CODE_PATH, "POST"), CUSTOMER_ORIGIN)
	}
	client.PostJSON(CODE_PATH, map[string]any{"phone_number": "+84901234567", "app": "customer"}).AssertStatus(http.StatusAccepted)
}

func newClient(t testing.TB) *laraveltest.Client {
	t.Helper()

	return tests.New(t, laraveltest.Env(map[string]string{"WEB_ORIGINS": CUSTOMER_ORIGIN + "," + PARTNER_ORIGIN}))
}

// askPermission sends what a browser sends before the real request.
func askPermission(t testing.TB, client *laraveltest.Client, webOrigin string, requestPath string, httpMethod string) *webtest.Response {
	t.Helper()

	preflightRequest, err := http.NewRequest(http.MethodOptions, requestPath, nil)
	if err != nil {
		t.Fatal(err)
	}
	preflightRequest.Header.Set("Origin", webOrigin)
	preflightRequest.Header.Set("Access-Control-Request-Method", httpMethod)
	preflightRequest.Header.Set("Access-Control-Request-Headers", "accept-language,authorization,content-type,idempotency-key")

	return client.Do(preflightRequest)
}

func assertAllowed(t testing.TB, apiAnswer *webtest.Response, webOrigin string) {
	t.Helper()
	apiAnswer.AssertHeader("Access-Control-Allow-Origin", webOrigin)
	if apiAnswer.Header.Get("Access-Control-Allow-Credentials") != "" {
		t.Error("cookies are allowed")
	}
}

func assertNotAllowed(t testing.TB, apiAnswer *webtest.Response) {
	t.Helper()
	if allowedOrigin := apiAnswer.Header.Get("Access-Control-Allow-Origin"); allowedOrigin != "" {
		t.Errorf("allowed for %q", allowedOrigin)
	}
}
