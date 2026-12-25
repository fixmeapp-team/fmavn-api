package catalog

import (
	"context"
	"net/http"
	"regexp"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

var serviceIdPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,49}$`)

// queryVisibleServices reads arrays as JSON, which the models can hold.
func queryVisibleServices() *db.Query {
	return db.Table("catalog.services").
		Select("id", "name", "description", "icon_url", "image_url", "minimum_notice_minutes", "maximum_days_ahead", "sort_order").
		SelectRaw("to_json(province_codes) as province_codes, to_json(week_days) as week_days").
		WhereEq("is_visible", true)
}

// findVisibleService returns an error that answers 404 when there is no such
// service or it is hidden.
func findVisibleService(ctx context.Context, serviceId string) (storedService, error) {
	if !serviceIdPattern.MatchString(serviceId) {
		return storedService{}, &web.Error{Status: http.StatusNotFound}
	}

	return queryVisibleServices().WhereEq("id", serviceId).First[storedService](ctx)
}

func queryVisibleOptions(serviceId string) *db.Query {
	return db.Table("catalog.service_options").
		Select("id", "property_type_id", "name", "description", "working_minutes", "price").
		WhereEq("service_id", serviceId).WhereEq("is_visible", true).
		OrderBy("sort_order").OrderBy("id")
}

func listVisibleAddOns(ctx context.Context, serviceId string) ([]storedAddOn, error) {
	return db.Select[storedAddOn](ctx, `
		select add_ons.id, name, description, icon_url, working_minutes, maximum_quantity, price
		from catalog.add_ons join catalog.service_add_ons on add_on_id = add_ons.id
		where service_id = ? and is_visible
		order by service_add_ons.sort_order, add_ons.id`, serviceId)
}

func listServiceBadges(ctx context.Context, serviceId string) ([]storedBadge, error) {
	return db.Select[storedBadge](ctx, `
		select name, description, icon_url
		from catalog.badges join catalog.service_badges on badge_id = badges.id
		where service_id = ?
		order by service_badges.sort_order, badges.id`, serviceId)
}

// listUsedPropertyTypes returns the property types of the visible options.
func listUsedPropertyTypes(ctx context.Context, serviceId string) ([]storedPropertyType, error) {
	return db.Select[storedPropertyType](ctx, `
		select id, name from catalog.property_types
		where id in (select property_type_id from catalog.service_options where service_id = ? and is_visible)
		order by sort_order, id`, serviceId)
}
