package migrations

import (
	"context"

	"go.laravel.com/schema"
)

func createWardsTable(ctx context.Context) error {
	return schema.Create(ctx, "geo.wards", func(table *schema.Blueprint) {
		table.String("code").Length(5).Primary()
		table.String("province_code").Length(2)
		table.String("name").Length(100)
		table.String("full_name").Length(100)
		table.String("search_name").Length(100).Collation("C")

		table.Foreign("province_code").References("geo.provinces", "code")
		table.Index("province_code", "search_name", "code")
	})
}
