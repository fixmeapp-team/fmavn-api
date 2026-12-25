package booking

import (
	"context"
	"errors"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"
)

// MISSED_START_GROUP is how many bookings one query reads.
const MISSED_START_GROUP = 100

// dueBooking is a booking that no partner took before its start.
type dueBooking struct {
	ID          uuid.UUID `db:"id"`
	ScheduledAt time.Time `db:"scheduled_at"`
}

// cancelMissedStarts cancels every booking that is still new at its start. Each
// has a transaction of its own, so one failure does not undo the others, and
// the next run tries it again. Running twice at once is harmless: changeStatus
// locks the booking and sees what the other run did.
func cancelMissedStarts(ctx context.Context) error {
	currentTime := date.Now(ctx)
	canceledCount, failedCount := 0, 0
	// The position goes past a booking that failed, so the loop always ends.
	var lastBooking dueBooking
	for {
		dueBookings, err := db.Select[dueBooking](ctx, `
			select id, scheduled_at from booking.bookings
			where status = 'new' and scheduled_at <= ? and (scheduled_at, id) > (?, ?)
			order by scheduled_at, id
			limit ?`, currentTime, lastBooking.ScheduledAt, lastBooking.ID, MISSED_START_GROUP)
		if err != nil {
			return err
		}
		for _, missedBooking := range dueBookings {
			_, err := changeStatus(ctx, model.Query[storedBooking]().WhereEq("id", missedBooking.ID), cancelWithoutPartner, nil, nil)
			switch {
			case err == nil:
				canceledCount++
			case errors.Is(err, errInvalidState):
				// A partner took it, or it was canceled, a moment ago.
			default:
				failedCount++
				slog.ErrorContext(ctx, "canceling a booking without a partner failed, the next run tries again", "booking_id", missedBooking.ID, "error", err)
			}
		}
		if len(dueBookings) < MISSED_START_GROUP {
			break
		}
		lastBooking = dueBookings[len(dueBookings)-1]
	}

	// Silent when there was nothing to do: this runs every minute.
	if canceledCount > 0 {
		slog.InfoContext(ctx, "bookings without a partner canceled", "canceled_count", canceledCount)
	}
	if failedCount > 0 {
		return fmt.Errorf("canceling failed for %d bookings without a partner", failedCount)
	}

	return nil
}
