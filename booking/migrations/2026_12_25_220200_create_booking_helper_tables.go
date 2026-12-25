package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createBookingHelperTables adds what makes booking numbers unique and lets an
// app repeat a request without booking twice.
func createBookingHelperTables(ctx context.Context) error {
	err := schema.Create(ctx, "booking.number_counters", func(table *schema.Blueprint) {
		// Year and month in Vietnam, such as 2612.
		table.String("month_code").Length(4).Primary()
		table.BigInteger("last_number")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "booking.request_keys", func(table *schema.Blueprint) {
		table.UUID("account_id")
		table.String("request_key").Length(128)
		table.Char("content_hash").Length(64)
		table.ForeignUUID("booking_id").References("booking.bookings").CascadeOnDelete()
		table.Timestamp("created_at")

		table.Primary("account_id", "request_key")
		table.Index("created_at")
	})
}
