package identity

import (
	"context"
	"fmt"
	"log/slog"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"
)

const (
	// PERSONAL_DATA_RETENTION leaves time to notice and repeat a failed clean-up
	// before the deadline.
	PERSONAL_DATA_RETENTION = 7 * 24 * time.Hour

	// PERSONAL_DATA_DEADLINE is what the contract promises (deleteMyAccount).
	PERSONAL_DATA_DEADLINE = 30 * 24 * time.Hour
)

// AccountDeleted is dispatched when a person deletes their account, so other
// modules can react. Listen with laravel.ListenAtDispatch: the changes then
// belong to the same transaction, and none can be forgotten.
type AccountDeleted struct {
	AccountId uuid.UUID
}

// LockActiveAccount makes other calls for the same account wait until the
// transaction ends, and refuses a deleted account. Call it first when a
// transaction saves something for an account, so that nothing is saved after
// the listeners of AccountDeleted ran, and limits per account hold for requests
// that arrive together.
func LockActiveAccount(txContext context.Context, accountId uuid.UUID) error {
	_, err := db.SelectOne[uuid.UUID](txContext, "select id from identity.accounts where id = ? and deleted_at is null for no key update", accountId)
	if db.IsNotFound(err) {
		return errUnauthenticated
	}

	return err
}

// deleteAccount ends all access at once. The personal data goes later, with
// removePersonalData.
func deleteAccount(ctx context.Context, accountId uuid.UUID) error {
	return db.Transaction(ctx, func(txContext context.Context) error {
		// A sign-in holds the same lock, so none can start a session in between.
		activeAccount, err := model.Query[storedAccount]().
			WhereEq("id", accountId).
			WhereNull("deleted_at").
			LockForUpdate().
			First(txContext)
		if db.IsNotFound(err) {
			return errUnauthenticated
		}
		if err != nil {
			return err
		}

		currentTime := date.Now(txContext)
		if err := model.Update(txContext, &activeAccount, db.Values{"deleted_at": currentTime}); err != nil {
			return err
		}
		_, err = db.Exec(txContext, "update identity.sessions set revoked_at = ?, updated_at = ? where account_id = ? and revoked_at is null",
			currentTime, currentTime, accountId)
		if err != nil {
			return err
		}

		return event.Dispatch(txContext, AccountDeleted{AccountId: accountId})
	})
}

// removePersonalData empties the accounts that were deleted long enough ago.
// The row and its id stay, because bookings and invoices will point to it.
func removePersonalData(ctx context.Context) error {
	currentTime := date.Now(ctx)
	accountIds, err := db.Select[uuid.UUID](ctx, `
		select id from identity.accounts
		where deleted_at <= ? and personal_data_removed_at is null
		order by deleted_at`, currentTime.Add(-PERSONAL_DATA_RETENTION))
	if err != nil {
		return err
	}

	failedCount := 0
	for _, accountId := range accountIds {
		if err := removeAccountData(ctx, accountId, currentTime); err != nil {
			failedCount++
			slog.ErrorContext(ctx, "removing personal data failed, the next run tries again", "account_id", accountId, "error", err)
		}
	}
	slog.InfoContext(ctx, "personal data of deleted accounts removed", "removed_count", len(accountIds)-failedCount, "failed_count", failedCount)

	overdueCount, err := db.SelectOne[int64](ctx, `
		select count(*) from identity.accounts
		where deleted_at < ? and personal_data_removed_at is null`, currentTime.Add(-PERSONAL_DATA_DEADLINE))
	if err != nil {
		return err
	}
	if overdueCount > 0 {
		slog.WarnContext(ctx, "personal data of deleted accounts is kept longer than 30 days", "account_count", overdueCount)
	}
	if failedCount > 0 {
		return fmt.Errorf("removing personal data failed for %d of %d accounts", failedCount, len(accountIds))
	}

	return nil
}

// removeAccountData has a transaction of its own, so one failure does not undo
// the other accounts.
func removeAccountData(ctx context.Context, accountId uuid.UUID, currentTime time.Time) error {
	return db.Transaction(ctx, func(txContext context.Context) error {
		_, err := db.Exec(txContext, `
			update identity.accounts
			set phone_number = null, display_name = null, email = null, gender = null, birth_on = null,
				language = default, personal_data_removed_at = ?, updated_at = ?
			where id = ? and deleted_at is not null`, currentTime, currentTime, accountId)

		return err
	})
}
