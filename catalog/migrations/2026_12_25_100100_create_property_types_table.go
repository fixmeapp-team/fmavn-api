package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createPropertyTypesTable(ctx context.Context) error {
	return schema.Create(ctx, "catalog.property_types", func(table *schema.Blueprint) {
		table.String("id").Length(50).Primary()
		table.JSONB("name")
		table.Integer("sort_order").Default(0)

		table.Check("property_types_id_check", SLUG_CHECK)
		table.Check("property_types_name_check", NAME_CHECK)
	})
}
