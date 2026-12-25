// Package system provides the health check and the supported languages.
package system

import laravel "go.laravel.com"

// SystemModule plugs the system module into the application (docs/modules.md).
type SystemModule struct{}

func (SystemModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Middleware(allowHealthOnAnyHost)
	appRegistrar.Middleware(func(middlewareStacks *laravel.Middleware) {
		// Without its proxy listed, the API sees every caller with the proxy's
		// IP address, and limits per IP address would hit everyone at once.
		if trustedProxies := appRegistrar.Env().List("TRUSTED_PROXIES"); len(trustedProxies) > 0 {
			middlewareStacks.Proxies = trustedProxies
		}
	})

	return nil
}
