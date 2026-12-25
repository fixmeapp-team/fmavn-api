package booking

import (
	"context"
	"log/slog"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/identity"
)

// closeAccountBookings runs inside the transaction that deletes the account.
func closeAccountBookings(txContext context.Context, deletedEvent identity.AccountDeleted) error {
	openBookings, err := queryBookings(deletedEvent.AccountId).
		WhereNotIn("status", closedStatuses).
		OrderBy("id").LockForUpdate().
		Get(txContext)
	if err != nil {
		return err
	}
	for _, openBooking := range openBookings {
		bookingQuery := model.Query[storedBooking]().WhereEq("id", openBooking.ID)
		if _, err := changeStatus(txContext, bookingQuery, cancelForDeletedAccount, nil, nil); err != nil {
			return err
		}
	}
	_, err = db.Exec(txContext, "update booking.bookings set account_deleted_at = ? where account_id = ?", date.Now(txContext), deletedEvent.AccountId)

	return err
}

// removePersonalData empties what tells who the customer was, after the same
// time as their account. Service, province, ward, time and price stay. After an
// error nothing changed, and the next night tries again.
func removePersonalData(ctx context.Context) error {
	currentTime := date.Now(ctx)
	removedCount, err := db.SelectOne[int64](ctx, `
		with emptied_bookings as (
			update booking.bookings
			set contact_name = null, contact_phone_number = null, street = null, address_note = null, latitude = null,
				longitude = null, note = null, cancel_reason = null, personal_data_removed_at = ?, updated_at = ?
			where account_deleted_at <= ? and personal_data_removed_at is null
			returning id
		), emptied_changes as (
			update booking.status_changes set reason = null
			where changed_by = 'customer' and booking_id in (select id from emptied_bookings)
		)
		select count(*) from emptied_bookings`,
		currentTime, currentTime, currentTime.Add(-identity.PERSONAL_DATA_RETENTION))
	if err != nil {
		return err
	}
	slog.InfoContext(ctx, "personal data removed from bookings of deleted accounts", "booking_count", removedCount)

	return nil
}
