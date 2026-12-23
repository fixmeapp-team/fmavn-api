// Package payment provides invoices, payment methods and gateway callbacks.
package payment

import (
	laravel "go.laravel.com"

	"app/payment/migrations"
)

// PaymentModule plugs the payment module into the application (docs/modules.md).
type PaymentModule struct{}

func (PaymentModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
