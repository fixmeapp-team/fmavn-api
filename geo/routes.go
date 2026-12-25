package geo

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"

	"app/support/requestlimits"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Get("/provinces", listProvinces).Middleware(requestlimits.PublicReadLimit{})
	apiRouter.Get("/provinces/{province_code}/wards", listProvinceWards).Middleware(requestlimits.PublicReadLimit{})
}
