package booking

import (
	"context"
	"slices"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
)

// BookingStatusChanged is dispatched after the status of a booking changed. A
// new booking has BookingCreated instead.
type BookingStatusChanged struct {
	BookingId  uuid.UUID
	FromStatus bookingStatus
	ToStatus   bookingStatus
}

// statusAction is a change that somebody can make, and from which statuses.
type statusAction struct {
	fromStatuses []bookingStatus
	toStatus     bookingStatus
	changedBy    bookingActor
	// systemReason is set when the system cancels.
	systemReason *systemReason
}

var (
	// cancelByCustomer is not possible any more when a partner took the job.
	cancelByCustomer = statusAction{
		fromStatuses: []bookingStatus{NEW_STATUS}, toStatus: CANCELED_STATUS, changedBy: CUSTOMER_ACTOR,
	}
	cancelWithoutPartner = statusAction{
		fromStatuses: []bookingStatus{NEW_STATUS}, toStatus: CANCELED_STATUS, changedBy: SYSTEM_ACTOR, systemReason: new(NO_PARTNER_REASON),
	}
	cancelForDeletedAccount = statusAction{
		fromStatuses: []bookingStatus{NEW_STATUS, ASSIGNED_STATUS, IN_PROGRESS_STATUS, CONFIRMING_STATUS},
		toStatus:     CANCELED_STATUS, changedBy: SYSTEM_ACTOR, systemReason: new(ACCOUNT_DELETED_REASON),
	}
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

// changeStatus is the only way to change the status of a saved booking. It
// locks the booking, so of two changes at the same moment the second one sees
// what the first one did. bookingQuery finds the one booking and leaves out
// those that the caller must not touch. accountId is who asked for it, and
// changeReason their words; the system has neither.
func changeStatus(ctx context.Context, bookingQuery *model.Builder[storedBooking], chosenAction statusAction, accountId *uuid.UUID, changeReason *string) (changedBooking storedBooking, err error) {
	err = db.Transaction(ctx, func(txContext context.Context) error {
		changedBooking, err = bookingQuery.LockForUpdate().First(txContext)
		if err != nil {
			return err
		}
		fromStatus := changedBooking.Status
		if !slices.Contains(chosenAction.fromStatuses, fromStatus) {
			return errInvalidState
		}

		changedValues := db.Values{"status": chosenAction.toStatus}
		if chosenAction.toStatus == CANCELED_STATUS {
			changedValues["canceled_at"] = date.Now(txContext)
			changedValues["canceled_by"] = chosenAction.changedBy
			changedValues["cancel_reason"] = changeReason
			changedValues["system_reason"] = chosenAction.systemReason
		}
		if err := model.Update(txContext, &changedBooking, changedValues); err != nil {
			return err
		}
		historyReason := changeReason
		if chosenAction.systemReason != nil {
			historyReason = new(string(*chosenAction.systemReason))
		}
		err := recordStatusChange(txContext, statusChange{
			bookingId: changedBooking.ID, fromStatus: fromStatus, toStatus: chosenAction.toStatus,
			changedBy: chosenAction.changedBy, accountId: accountId, changeReason: historyReason,
		})
		if err != nil {
			return err
		}

		return event.Dispatch(txContext, BookingStatusChanged{BookingId: changedBooking.ID, FromStatus: fromStatus, ToStatus: chosenAction.toStatus})
	})

	return changedBooking, err
}

func recordStatusChange(txContext context.Context, newChange statusChange) error {
	_, err := db.Exec(txContext, `
		insert into booking.status_changes (id, booking_id, from_status, to_status, changed_by, account_id, reason, created_at)
		values (?, ?, nullif(?, ''), ?, ?, ?, ?, ?)`,
		uuid.NewV7(), newChange.bookingId, newChange.fromStatus, newChange.toStatus, newChange.changedBy, newChange.accountId, newChange.changeReason, date.Now(txContext))

	return err
}
