package system

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Get("/health", showHealthStatus)
}
