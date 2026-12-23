// Package messaging provides the chat between customer and partner on a booking.
package messaging

import (
	laravel "go.laravel.com"

	"app/messaging/migrations"
)

// MessagingModule plugs the messaging module into the application (docs/modules.md).
type MessagingModule struct{}

func (MessagingModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)

	return nil
}
