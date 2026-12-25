package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func addCancellationToBookings(ctx context.Context) error {
	return schema.Alter(ctx, "booking.bookings", func(table *schema.Blueprint) {
		// Why the system canceled. The API makes the text in the language of the
		// reader.
		table.Enum("system_reason", "no_partner", "account_deleted").Nullable()
		// Starts the time after which the personal data goes.
		table.Timestamp("account_deleted_at").Nullable()

		table.Check("bookings_canceled_by_system_check", "coalesce(canceled_by = 'system', false) = (system_reason is not null)")
	})
}
