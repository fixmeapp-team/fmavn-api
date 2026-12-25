package booking

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Post("/bookings", bookService)
}
