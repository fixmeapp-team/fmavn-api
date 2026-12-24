// Package notification provides push, SMS and email delivery and the in-app inbox.
package notification

import (
	laravel "go.laravel.com"

	"app/notification/migrations"
)

// NotificationModule plugs the notification module into the application (docs/modules.md).
type NotificationModule struct{}

func (NotificationModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Jobs(sendTextMessage{})
	appRegistrar.Migrations(migrations.All...)

	return nil
}
