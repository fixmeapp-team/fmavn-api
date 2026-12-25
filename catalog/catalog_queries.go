package catalog

import (
	"context"
	"net/http"
	"regexp"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/web"
)

var serviceIdPattern = regexp.MustCompile(`^[a-z][a-z0-9_]{0,49}$`)

// queryVisibleServices reads arrays as JSON, which the models can hold, and
// times of day as the contract shows them.
func queryVisibleServices() *db.Query {
	return db.Table("catalog.services").
		Select("id", "name", "description", "icon_url", "image_url", "minimum_notice_minutes", "maximum_days_ahead", "sort_order").
		SelectRaw("to_json(province_codes) as province_codes, to_json(week_days) as week_days").
		SelectRaw("to_char(earliest_start_time, 'HH24:MI') as earliest_start_time, to_char(latest_end_time, 'HH24:MI') as latest_end_time").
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

// listFittingSurcharges returns every active surcharge for this option and
// start. Dates, week days and times are Vietnamese; the time counts in whole
// minutes, so a surcharge until 21:00 includes 21:00:59.
func listFittingSurcharges(ctx context.Context, serviceId string, chosenOption storedOption, localStart time.Time) ([]storedSurcharge, error) {
	startDate, startTime := localStart.Format(time.DateOnly), localStart.Format("15:04")

	return db.Select[storedSurcharge](ctx, `
		select name, fixed_amount, basis_points
		from catalog.surcharges
		where service_id = ? and is_active
			and (option_id is null or option_id = ?)
			and (property_type_id is null or property_type_id = ?)
			and (starts_on is null or starts_on <= ?::date)
			and (ends_on is null or ends_on >= ?::date)
			and extract(isodow from ?::date) = any(week_days)
			and (from_time is null or ?::time between from_time and until_time)
		order by id`,
		serviceId, chosenOption.ID, chosenOption.PropertyTypeID, startDate, startDate, startDate, startTime)
}

// listUsedPropertyTypes returns the property types of the visible options.
func listUsedPropertyTypes(ctx context.Context, serviceId string) ([]storedPropertyType, error) {
	return db.Select[storedPropertyType](ctx, `
		select id, name from catalog.property_types
		where id in (select property_type_id from catalog.service_options where service_id = ? and is_visible)
		order by sort_order, id`, serviceId)
}
