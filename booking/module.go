// Package booking provides the booking lifecycle and dispatch to partners.
package booking

import (
	laravel "go.laravel.com"

	"app/booking/migrations"
)

// BookingModule plugs the booking module into the application (docs/modules.md).
type BookingModule struct{}

func (BookingModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Listeners(laravel.ListenAtDispatch(closeAccountBookings))
	appRegistrar.Schedule(scheduleCommands)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
