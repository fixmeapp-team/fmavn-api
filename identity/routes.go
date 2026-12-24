package identity

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Post("/auth/otp", requestOtp)
	apiRouter.Post("/auth/otp/verify", verifyOtp)
	apiRouter.Post("/auth/token/refresh", refreshTokens)
	apiRouter.Post("/auth/sign-out", signOut)

	apiRouter.Get("/me", showOwnAccount)
	apiRouter.Patch("/me", updateOwnAccount)
	apiRouter.Delete("/me", deleteOwnAccount)
}
