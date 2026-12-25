// Package migrations holds the migrations of the booking module. They create and
// change objects in the "booking" PostgreSQL schema only (ADR 0002).
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_25_220000_create_bookings_table", Run: createBookingsTable},
	{Name: "2026_12_25_220100_create_booking_parts_tables", Run: createBookingPartsTables},
	{Name: "2026_12_25_220200_create_booking_helper_tables", Run: createBookingHelperTables},
	{Name: "2026_12_25_230000_add_cancellation_to_bookings", Run: addCancellationToBookings},
	{Name: "2026_12_25_231000_add_new_bookings_index", Run: addNewBookingsIndex},
}
