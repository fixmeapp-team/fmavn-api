package customer

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Get("/me/addresses", listAddresses)
	apiRouter.Post("/me/addresses", addAddress)
	apiRouter.Get("/me/addresses/{address_id}", showAddress)
	apiRouter.Patch("/me/addresses/{address_id}", changeAddress)
	apiRouter.Delete("/me/addresses/{address_id}", removeAddress)
}
