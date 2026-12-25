package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createServiceOptionsTable(ctx context.Context) error {
	return schema.Create(ctx, "catalog.service_options", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("service_id").Length(50).References("catalog.services")
		table.String("property_type_id").Length(50).Nullable().References("catalog.property_types")
		table.JSONB("name")
		table.JSONB("description").Nullable()
		table.Integer("working_minutes").Nullable()
		// Whole đồng.
		table.BigInteger("price")
		table.Integer("sort_order").Default(0)
		table.Boolean("is_visible").Default(false)
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		// Lets a surcharge prove that its option belongs to its service.
		table.Unique("service_id", "id")
		table.Check("service_options_name_check", NAME_CHECK)
		table.Check("service_options_description_check", DESCRIPTION_CHECK)
		table.Check("service_options_working_minutes_check", "working_minutes > 0")
		table.Check("service_options_price_check", "price >= 0")
	})
}
