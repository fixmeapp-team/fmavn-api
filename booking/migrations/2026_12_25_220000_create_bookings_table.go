package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createBookingsTable copies names, address and price into the booking, so later
// changes elsewhere do not change it. It refers to other modules without foreign
// keys: a module does not touch the tables of another one.
func createBookingsTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create schema if not exists booking"); err != nil {
		return err
	}

	return schema.Create(ctx, "booking.bookings", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.UUID("account_id")
		table.String("code").Length(20).Unique()
		table.Enum("status", "new", "assigned", "in_progress", "confirming", "completed", "canceled")

		table.String("service_id").Length(50)
		table.JSONB("service_name")
		table.UUID("option_id")
		table.JSONB("option_name")
		table.Timestamp("scheduled_at")
		table.Integer("working_minutes").Nullable()

		// Personal data can be empty only after it was removed.
		table.String("contact_name").Length(100).Nullable()
		table.String("contact_phone_number").Length(20).Nullable()
		table.String("province_code").Length(2)
		table.String("province_name").Length(100)
		table.String("ward_code").Length(5)
		table.String("ward_name").Length(100)
		table.String("street").Length(200).Nullable()
		table.String("address_note").Length(500).Nullable()
		table.Double("latitude").Nullable()
		table.Double("longitude").Nullable()
		table.String("note").Length(1000).Nullable()

		table.Enum("payment_method", "cash", "bank_transfer", "momo")
		// Whole đồng.
		table.BigInteger("total")
		table.Timestamp("canceled_at").Nullable()
		table.Enum("canceled_by", "customer", "partner", "staff", "system").Nullable()
		// The words of the person who canceled.
		table.String("cancel_reason").Length(500).Nullable()
		table.Timestamp("personal_data_removed_at").Nullable()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Index("account_id", "created_at", "id")
		table.Check("bookings_total_check", "total >= 0")
		table.Check("bookings_canceled_check", "(status = 'canceled') = (canceled_at is not null) and (canceled_at is null) = (canceled_by is null)")
		table.Check("bookings_personal_data_check", `personal_data_removed_at is not null or (contact_name is not null
			and contact_phone_number is not null and street is not null and latitude is not null and longitude is not null)`)
	})
}
