package booking

import (
	"context"

	"go.laravel.com/schedule"
)

// scheduleCommands cleans up at night in Vietnam. Times are UTC.
func scheduleCommands(ctx context.Context, appSchedule *schedule.Schedule) {
	appSchedule.Call("booking.remove-old-request-keys", removeOldRequestKeys).DailyAt("19:40")
}
