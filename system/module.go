// Package system provides the health check, the supported languages and the
// rules for calls from web apps.
package system

import (
	laravel "go.laravel.com"
	"go.laravel.com/middleware"
)

// SystemModule plugs the system module into the application (docs/modules.md).
type SystemModule struct{}

func (SystemModule) Register(appRegistrar *laravel.Registrar) error {
	webOrigins, err := loadWebOrigins(appRegistrar.Env())
	if err != nil {
		return err
	}

	appRegistrar.API(registerRoutes)
	appRegistrar.Middleware(allowHealthOnAnyHost)
	appRegistrar.Middleware(func(middlewareStacks *laravel.Middleware) {
		allowWebOrigins(middlewareStacks, webOrigins)
	})
	appRegistrar.Middleware(func(middlewareStacks *laravel.Middleware) {
		// The framework would turn "" into null, but null clears a field in this
		// API while "" is a mistake.
		middlewareStacks.Remove(middleware.ConvertEmptyStrings{})
	})
	appRegistrar.Middleware(func(middlewareStacks *laravel.Middleware) {
		// Without its proxy listed, the API sees every caller with the proxy's
		// IP address, and limits per IP address would hit everyone at once.
		if trustedProxies := appRegistrar.Env().List("TRUSTED_PROXIES"); len(trustedProxies) > 0 {
			middlewareStacks.Proxies = trustedProxies
		}
	})

	return nil
}
