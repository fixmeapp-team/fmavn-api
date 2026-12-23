// Package identity provides accounts, phone OTP sign-in and access tokens.
package identity

import (
	laravel "go.laravel.com"

	"app/identity/migrations"
)

// IdentityModule plugs the identity module into the application (docs/modules.md).
type IdentityModule struct{}

func (IdentityModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
