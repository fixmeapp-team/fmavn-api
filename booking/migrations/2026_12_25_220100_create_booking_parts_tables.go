package migrations

import (
	"context"

	"go.laravel.com/schema"
)

// createBookingPartsTables adds what belongs to one booking.
func createBookingPartsTables(ctx context.Context) error {
	err := schema.Create(ctx, "booking.price_lines", func(table *schema.Blueprint) {
		table.ForeignUUID("booking_id").References("booking.bookings").CascadeOnDelete()
		table.Integer("line_number")
		table.Enum("line_type", "option", "add_on", "surcharge")
		table.UUID("add_on_id").Nullable()
		table.JSONB("name")
		table.Integer("quantity")
		// Whole đồng.
		table.BigInteger("unit_price")
		table.BigInteger("amount")

		table.Primary("booking_id", "line_number")
		table.Check("price_lines_amount_check", "amount = quantity * unit_price")
		table.Check("price_lines_add_on_check", "(line_type = 'add_on') = (add_on_id is not null)")
	})
	if err != nil {
		return err
	}

	// The history of a booking. Rows are added, never changed.
	return schema.Create(ctx, "booking.status_changes", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.ForeignUUID("booking_id").References("booking.bookings").CascadeOnDelete()
		table.String("from_status").Length(20).Nullable()
		table.String("to_status").Length(20)
		table.Enum("changed_by", "customer", "partner", "staff", "system")
		table.UUID("account_id").Nullable()
		table.String("reason").Length(500).Nullable()
		table.Timestamp("created_at")

		table.Index("booking_id", "created_at")
	})
}
