package catalog

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/support/requestlimits"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Get("/services", listServices).Middleware(requestlimits.PublicReadLimit{})
	apiRouter.Get("/services/{service_id}", showService).Middleware(requestlimits.PublicReadLimit{})
	apiRouter.Post("/services/{service_id}/price", showServicePrice).Middleware(requestlimits.PublicReadLimit{})
}
