package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createBadgesTable(ctx context.Context) error {
	err := schema.Create(ctx, "catalog.badges", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.JSONB("name")
		table.JSONB("description").Nullable()
		table.Text("icon_url").Nullable()

		table.Check("badges_name_check", NAME_CHECK)
		table.Check("badges_description_check", DESCRIPTION_CHECK)
		table.Check("badges_icon_url_check", ICON_URL_CHECK)
	})
	if err != nil {
		return err
	}

	return schema.Create(ctx, "catalog.service_badges", func(table *schema.Blueprint) {
		table.String("service_id").Length(50).References("catalog.services")
		table.UUID("badge_id").References("catalog.badges")
		table.Integer("sort_order").Default(0)

		table.Primary("service_id", "badge_id")
	})
}
