// Package geo provides provinces and wards.
package geo

import (
	laravel "go.laravel.com"

	"app/geo/migrations"
)

// GeoModule plugs the geo module into the application (docs/modules.md).
type GeoModule struct{}

func (GeoModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Commands(loadUnits{})
	appRegistrar.Migrations(migrations.All...)

	return nil
}
