package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createAddOnsTable(ctx context.Context) error {
	err := schema.Create(ctx, "catalog.add_ons", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.JSONB("name")
		table.JSONB("description").Nullable()
		table.Text("icon_url").Nullable()
		table.Integer("working_minutes").Default(0)
		table.Integer("maximum_quantity").Default(1)
		// Whole đồng, for one.
		table.BigInteger("price")
		table.Boolean("is_visible").Default(false)
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Check("add_ons_name_check", NAME_CHECK)
		table.Check("add_ons_description_check", DESCRIPTION_CHECK)
		table.Check("add_ons_icon_url_check", ICON_URL_CHECK)
		table.Check("add_ons_working_minutes_check", "working_minutes >= 0")
		table.Check("add_ons_maximum_quantity_check", "maximum_quantity >= 1")
		table.Check("add_ons_price_check", "price >= 0")
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "catalog.service_add_ons", func(table *schema.Blueprint) {
		table.String("service_id").Length(50).References("catalog.services")
		table.UUID("add_on_id").References("catalog.add_ons")
		table.Integer("sort_order").Default(0)

		table.Primary("service_id", "add_on_id")
	})
}
