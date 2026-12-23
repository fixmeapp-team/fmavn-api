// Package catalog provides the services on offer, their prices, surcharges
// and add-ons.
package catalog

import (
	laravel "go.laravel.com"

	"app/catalog/migrations"
)

// CatalogModule plugs the catalog module into the application (docs/modules.md).
type CatalogModule struct{}

func (CatalogModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
