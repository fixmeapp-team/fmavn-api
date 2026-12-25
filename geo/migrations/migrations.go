// Package migrations holds the migrations of the geo module. They create and
// change objects in the "geo" PostgreSQL schema only (ADR 0002).
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_25_090000_create_provinces_table", Run: createProvincesTable},
	{Name: "2026_12_25_090100_create_wards_table", Run: createWardsTable},
}
