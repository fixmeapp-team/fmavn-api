// Package promotion provides vouchers and their use.
package promotion

import (
	laravel "go.laravel.com"

	"app/promotion/migrations"
)

// PromotionModule plugs the promotion module into the application (docs/modules.md).
type PromotionModule struct{}

func (PromotionModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
