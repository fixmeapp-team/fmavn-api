package booking

import (
	"context"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
)

// statusChange is one step in the history of a booking.
type statusChange struct {
	bookingId uuid.UUID
	// fromStatus is empty for a new booking.
	fromStatus   bookingStatus
	toStatus     bookingStatus
	changedBy    bookingActor
	accountId    *uuid.UUID
	changeReason *string
}

func recordStatusChange(txContext context.Context, newChange statusChange) error {
	_, err := db.Exec(txContext, `
		insert into booking.status_changes (id, booking_id, from_status, to_status, changed_by, account_id, reason, created_at)
		values (?, ?, nullif(?, ''), ?, ?, ?, ?, ?)`,
		uuid.NewV7(), newChange.bookingId, newChange.fromStatus, newChange.toStatus, newChange.changedBy, newChange.accountId, newChange.changeReason, date.Now(txContext))

	return err
}
