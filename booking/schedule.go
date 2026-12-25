package booking

import (
	"context"
	"time"

	"go.laravel.com/schedule"
)

// scheduleCommands cleans up at night in Vietnam. Times are UTC. A slow run of
// the first task does not start a second one next to it.
func scheduleCommands(ctx context.Context, appSchedule *schedule.Schedule) {
	appSchedule.Call("booking.cancel-missed-starts", cancelMissedStarts).EveryMinute().WithoutOverlappingFor(10 * time.Minute)
	appSchedule.Call("booking.remove-old-request-keys", removeOldRequestKeys).DailyAt("19:40")
	appSchedule.Call("booking.remove-personal-data", removePersonalData).DailyAt("19:50")
}
