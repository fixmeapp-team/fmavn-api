// Package identity provides accounts, phone OTP sign-in and access tokens.
package identity

import (
	laravel "go.laravel.com"

	"app/identity/migrations"
)

// IdentityModule plugs the identity module into the application (docs/modules.md).
type IdentityModule struct{}

func (IdentityModule) Register(appRegistrar *laravel.Registrar) error {
	tokenIssuer, err := loadAccessTokenKeys(appRegistrar.Env(), appRegistrar.Config().App.Env)
	if err != nil {
		return err
	}

	loadedSettings, err := loadSignInSettings(appRegistrar.Env(), appRegistrar.Config().App.Env)
	if err != nil {
		return err
	}

	appRegistrar.Services(tokenIssuer)
	appRegistrar.Services(loadedSettings)
	appRegistrar.Middleware(func(middlewareStacks *laravel.Middleware) {
		middlewareStacks.API.Append(AccessTokenCheck{})
	})
	appRegistrar.API(registerRoutes)
	appRegistrar.Commands(makeAccessTokenKey{})
	appRegistrar.Schedule(scheduleCleanUps)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
