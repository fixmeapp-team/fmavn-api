package migrations

import (
	"context"

	"go.laravel.com/db"
	"go.laravel.com/schema"
)

func createProvincesTable(ctx context.Context) error {
	if _, err := db.Exec(ctx, "create schema if not exists geo"); err != nil {
		return err
	}

	return schema.Create(ctx, "geo.provinces", func(table *schema.Blueprint) {
		table.String("code").Length(2).Primary()
		table.String("name").Length(100)
		table.String("full_name").Length(100)
		// Lower case without accents, for searching and sorting. The collation
		// makes the order the same on every server.
		table.String("search_name").Length(100).Collation("C")
	})
}
