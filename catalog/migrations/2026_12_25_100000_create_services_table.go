package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

// Texts that customers read are jsonb, one entry per language. Vietnamese is
// what everyone falls back to (contracts ADR 0012), so it must be there.
const (
	NAME_CHECK        = "coalesce(trim(name->>'vi'), '') <> ''"
	DESCRIPTION_CHECK = "description is null or coalesce(trim(description->>'vi'), '') <> ''"
	ICON_URL_CHECK    = "icon_url like 'https://%'"
	SLUG_CHECK        = "id ~ '^[a-z][a-z0-9_]*$'"
	// WEEK_DAYS_CHECK allows 1 (Monday) to 7 (Sunday), as isodow in PostgreSQL.
	WEEK_DAYS_CHECK = "cardinality(week_days) > 0 and week_days <@ array[1, 2, 3, 4, 5, 6, 7]::smallint[]"
)

func createServicesTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create schema if not exists catalog"); err != nil {
		return err
	}

	err := schema.Create(ctx, "catalog.services", func(table *schema.Blueprint) {
		table.String("id").Length(50).Primary()
		table.JSONB("name")
		table.JSONB("description").Nullable()
		table.Text("icon_url").Nullable()
		table.Text("image_url").Nullable()
		table.Integer("minimum_notice_minutes").Default(0)
		table.Integer("maximum_days_ahead").Nullable()
		table.Integer("sort_order").Default(0)
		// Bookings refer to services, so staff hide one instead of deleting it.
		table.Boolean("is_visible").Default(false)
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Check("services_id_check", SLUG_CHECK)
		table.Check("services_name_check", NAME_CHECK)
		table.Check("services_description_check", DESCRIPTION_CHECK)
		table.Check("services_icon_url_check", ICON_URL_CHECK)
		table.Check("services_image_url_check", "image_url like 'https://%'")
		table.Check("services_minimum_notice_minutes_check", "minimum_notice_minutes >= 0")
		table.Check("services_maximum_days_ahead_check", "maximum_days_ahead >= 0")
	})
	if err != nil {
		return err
	}
	// The schema builder has no array columns.
	_, err = db.Exec(ctx, `alter table catalog.services
		add column province_codes varchar(2)[] not null default '{}',
		add column week_days smallint[] not null default '{1,2,3,4,5,6,7}',
		add constraint services_week_days_check check (`+WEEK_DAYS_CHECK+`)`)

	return err
}
