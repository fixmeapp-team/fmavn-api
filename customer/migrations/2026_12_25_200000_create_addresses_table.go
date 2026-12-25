package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// createAddressesTable refers to identity, geo and catalog without foreign keys:
// a module does not touch the tables of another one.
func createAddressesTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create schema if not exists customer"); err != nil {
		return err
	}

	return schema.Create(ctx, "customer.addresses", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.UUID("account_id")
		table.String("name").Length(50)
		table.String("contact_name").Length(100)
		table.String("contact_phone_number").Length(20)
		table.String("province_code").Length(2)
		table.String("ward_code").Length(5)
		table.String("street").Length(200)
		table.String("note").Length(500).Nullable()
		table.Double("latitude")
		table.Double("longitude")
		table.String("property_type_id").Length(50).Nullable()
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Index("account_id", "created_at", "id")
	})
}
