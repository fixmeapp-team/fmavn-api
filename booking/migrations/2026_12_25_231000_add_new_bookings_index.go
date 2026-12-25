package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addNewBookingsIndex keeps the search for missed starts fast: it runs every
// minute, and few bookings are new.
func addNewBookingsIndex(ctx context.Context) error {
	_, err := db.Exec(ctx, "create index bookings_new_scheduled_at_index on booking.bookings (scheduled_at, id) where status = 'new'")

	return err
}
