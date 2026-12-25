package migrations

import (
	"context"

	"go.laravel.com/db"
)

// addWorkingHoursToServices sets the hours that the owner decided for every
// service (FMA-80). They are Vietnamese times, on one day.
func addWorkingHoursToServices(ctx context.Context) error {
	_, err := db.Exec(ctx, `alter table catalog.services
		add column earliest_start_time time(0) not null default '07:00',
		add column latest_end_time time(0) not null default '22:00',
		add constraint services_working_hours_check check (earliest_start_time < latest_end_time and latest_end_time < '24:00')`)

	return err
}
