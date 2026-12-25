package booking

import (
	"go.laravel.com/config"
	"go.laravel.com/routing"
)

func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
	apiRouter.Get("/bookings", listBookings)
	apiRouter.Post("/bookings", bookService)
	apiRouter.Get("/bookings/{booking_id}", showBooking)
	apiRouter.Post("/bookings/{booking_id}/cancel", cancelBooking)
}
