// Package customer provides customer profiles and addresses.
package customer

import (
	laravel "go.laravel.com"

	"app/customer/migrations"
)

// CustomerModule plugs the customer module into the application (docs/modules.md).
type CustomerModule struct{}

func (CustomerModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Listeners(laravel.ListenAtDispatch(removeAddresses))
	appRegistrar.Migrations(migrations.All...)

	return nil
}
