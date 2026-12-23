// Package admin provides the back office: staff access and exports.
package admin

import (
	laravel "go.laravel.com"

	"app/admin/migrations"
)

// AdminModule plugs the admin module into the application (docs/modules.md).
type AdminModule struct{}

func (AdminModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
