// Package partner provides partner onboarding, documents and approval.
package partner

import (
	laravel "go.laravel.com"

	"app/partner/migrations"
)

// PartnerModule plugs the partner module into the application (docs/modules.md).
type PartnerModule struct{}

func (PartnerModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
