// Package system provides the health check and the supported languages.
package system

import laravel "go.laravel.com"

// SystemModule plugs the system module into the application (docs/modules.md).
type SystemModule struct{}

func (SystemModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Middleware(allowHealthOnAnyHost)

	return nil
}
