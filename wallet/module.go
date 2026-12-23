// Package wallet provides partner wallets and their entries.
package wallet

import (
	laravel "go.laravel.com"

	"app/wallet/migrations"
)

// WalletModule plugs the wallet module into the application (docs/modules.md).
type WalletModule struct{}

func (WalletModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
