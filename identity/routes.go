package identity

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Post("/auth/otp", requestOtp)
	apiRouter.Post("/auth/otp/verify", verifyOtp)
}
