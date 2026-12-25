package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createSurchargesTable(ctx context.Context) error {
	err := schema.Create(ctx, "catalog.surcharges", func(table *schema.Blueprint) {
		table.UUID("id").Primary()
		table.String("service_id").Length(50).References("catalog.services")
		// Empty means every option, or options for every property type.
		table.UUID("option_id").Nullable()
		table.String("property_type_id").Length(50).Nullable().References("catalog.property_types")
		table.JSONB("name")
		// Vietnamese dates and times; the first and the last one are included.
		table.Date("starts_on").Nullable()
		table.Date("ends_on").Nullable()
		table.Time("from_time").Nullable()
		table.Time("until_time").Nullable()
		// Whole đồng, and hundredths of a percent: 1250 is 12.5 %.
		table.BigInteger("fixed_amount").Default(0)
		table.Integer("basis_points").Default(0)
		table.Boolean("is_active").Default(false)
		table.Timestamp("created_at")
		table.Timestamp("updated_at")

		table.Foreign("service_id", "option_id").References("catalog.service_options", "service_id", "id")
		table.Index("service_id")
		table.Check("surcharges_name_check", NAME_CHECK)
		table.Check("surcharges_dates_check", "starts_on <= ends_on")
		// A surcharge over midnight needs two rows, so its week days stay clear.
		table.Check("surcharges_times_check", "(from_time is null) = (until_time is null) and (from_time is null or from_time <= until_time)")
		table.Check("surcharges_amount_check", "fixed_amount >= 0 and basis_points >= 0 and fixed_amount + basis_points > 0")
	})
	if err != nil {
		return err
	}
	_, err = db.Exec(ctx, `alter table catalog.surcharges
		add column week_days smallint[] not null default '{1,2,3,4,5,6,7}',
		add constraint surcharges_week_days_check check (`+WEEK_DAYS_CHECK+`)`)

	return err
}
