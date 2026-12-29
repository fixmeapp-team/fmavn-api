package system

import (
	"fmt"
	"net/http"
	"net/url"
	"strings"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/middleware"
)

// loadWebOrigins reads the addresses of our web apps. Only pages from these
// addresses may read answers of the API in a browser (CORS). Phones and servers
// send no origin and are not affected.
func loadWebOrigins(appEnv *config.Env) ([]string, error) {
	webOrigins := appEnv.List("WEB_ORIGINS")
	for _, webOrigin := range webOrigins {
		if !isExactOrigin(webOrigin) {
			return nil, fmt.Errorf("WEB_ORIGINS: %q is not an exact address like https://app.example.com", webOrigin)
		}
	}

	return webOrigins, nil
}

// isExactOrigin accepts what a browser sends as Origin: scheme, host and port,
// without a path. A wildcard would let other websites in.
func isExactOrigin(webOrigin string) bool {
	parsedAddress, err := url.Parse(webOrigin)
	if err != nil || strings.Contains(webOrigin, "*") || parsedAddress.Hostname() == "" {
		return false
	}

	return (parsedAddress.Scheme == "https" || parsedAddress.Scheme == "http") &&
		webOrigin == parsedAddress.Scheme+"://"+strings.ToLower(parsedAddress.Host)
}

// allowWebOrigins replaces the framework's CORS rules, which open /api to every
// website.
func allowWebOrigins(middlewareStacks *laravel.Middleware, webOrigins []string) {
	if len(webOrigins) == 0 {
		// An empty list would allow everyone.
		middlewareStacks.Remove(middleware.HandleCORS{})

		return
	}

	middlewareStacks.Replace(middleware.HandleCORS{
		Paths:          []string{"v1/*"},
		AllowedOrigins: webOrigins,
		AllowedMethods: []string{http.MethodGet, http.MethodPost, http.MethodPut, http.MethodPatch, http.MethodDelete},
		AllowedHeaders: []string{"Authorization", "Content-Type", "Accept-Language", "Idempotency-Key"},
		// Retry-After is the waiting time of a 429. Date lets an app compare
		// times such as resend_at without trusting the clock of the device.
		ExposedHeaders: []string{"Retry-After", "Date"},
		MaxAge:         time.Hour,
	})
}
