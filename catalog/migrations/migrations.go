// Package migrations holds the migrations of the catalog module. They create and
// change objects in the "catalog" PostgreSQL schema only (ADR 0002).
package migrations

import "go.laravel.com/db"

var All = []db.Migration{
	{Name: "2026_12_25_100000_create_services_table", Run: createServicesTable},
	{Name: "2026_12_25_100100_create_property_types_table", Run: createPropertyTypesTable},
	{Name: "2026_12_25_100200_create_service_options_table", Run: createServiceOptionsTable},
	{Name: "2026_12_25_100300_create_add_ons_table", Run: createAddOnsTable},
	{Name: "2026_12_25_100400_create_badges_table", Run: createBadgesTable},
	{Name: "2026_12_25_100500_create_surcharges_table", Run: createSurchargesTable},
	{Name: "2026_12_25_210000_add_working_hours_to_services", Run: addWorkingHoursToServices},
}
