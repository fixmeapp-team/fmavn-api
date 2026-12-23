package bootstrap

import (
	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/web"

	"app/admin"
	"app/booking"
	"app/catalog"
	"app/commands"
	"app/customer"
	"app/database/migrations"
	"app/database/schema"
	"app/database/seeders"
	"app/geo"
	"app/identity"
	"app/jobs"
	"app/listeners"
	"app/messaging"
	"app/notification"
	"app/partner"
	"app/payment"
	"app/promotion"
	"app/routes"
	"app/services"
	"app/support/apiproblems"
	"app/system"
	"app/wallet"
)

// businessModules lists every business-domain module; a module that is not
// listed here does not run (docs/modules.md).
var businessModules = []laravel.Package{
	system.SystemModule{},
	identity.IdentityModule{},
	customer.CustomerModule{},
	partner.PartnerModule{},
	catalog.CatalogModule{},
	booking.BookingModule{},
	payment.PaymentModule{},
	wallet.WalletModule{},
	promotion.PromotionModule{},
	messaging.MessagingModule{},
	notification.NotificationModule{},
	geo.GeoModule{},
	admin.AdminModule{},
}

// Options builds the API-only application: JSON routes under /v1, no web
// routes, sessions or views (ADR 0001).
func Options() laravel.Options {
	return laravel.Options{
		Packages: businessModules,

		// Health stays empty: the contract's GET /v1/health replaces the
		// framework's HTML health page (system/routes.go).
		Routes: laravel.Routes{
			API:       routes.API,
			APIPrefix: "/v1",
		},
		Errors: web.Errors{
			Respond: apiproblems.RespondWithProblem,
		},

		Drivers:    []db.Driver{postgres.Driver},
		Migrations: migrations.All,
		Schema:     schema.Dumps,
		Seeders:    seeders.All,

		Commands:  commands.All,
		Schedule:  commands.Schedule,
		Listeners: listeners.All,
		Jobs:      jobs.All,

		Services: laravel.BuildServices(services.New),
	}
}
