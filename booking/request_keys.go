package booking

import (
	"context"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"log/slog"
	"regexp"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/support/listpages"
)

const (
	REQUEST_KEY_HEADER = "Idempotency-Key"

	// REQUEST_KEY_RETENTION is what the contract promises (createBooking).
	REQUEST_KEY_RETENTION = 24 * time.Hour
)

var requestKeyPattern = regexp.MustCompile(`^[A-Za-z0-9_-]{8,128}$`)

func readRequestKey(webRequest *web.Request) (string, error) {
	requestKey := webRequest.Header.Get(REQUEST_KEY_HEADER)
	if !requestKeyPattern.MatchString(requestKey) {
		return "", listpages.NewParameterError(REQUEST_KEY_HEADER, "Send an Idempotency-Key of 8 to 128 letters, digits, dashes or underscores, such as a UUID")
	}

	return requestKey, nil
}

// hashContent tells whether two requests with the same key ask for the same.
func hashContent(requestBody bookingCreateBody) (string, error) {
	requestBody.ScheduledAt = requestBody.ScheduledAt.UTC()
	contentJson, err := json.Marshal(requestBody)
	if err != nil {
		return "", err
	}
	contentHash := sha256.Sum256(contentJson)

	return hex.EncodeToString(contentHash[:]), nil
}

// findRequestBooking returns the booking that this key already made, or nil. A
// key that is too old counts as unused.
func findRequestBooking(txContext context.Context, accountId uuid.UUID, requestKey string, contentHash string) (*uuid.UUID, error) {
	savedKey, err := db.Table("booking.request_keys").
		Select("content_hash", "booking_id", "created_at").
		WhereEq("account_id", accountId).WhereEq("request_key", requestKey).
		First[storedRequestKey](txContext)
	if db.IsNotFound(err) {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	if !savedKey.CreatedAt.After(date.Now(txContext).Add(-REQUEST_KEY_RETENTION)) {
		_, err := db.Exec(txContext, "delete from booking.request_keys where account_id = ? and request_key = ?", accountId, requestKey)

		return nil, err
	}
	if savedKey.ContentHash != contentHash {
		return nil, errKeyReused
	}

	return &savedKey.BookingID, nil
}

func saveRequestKey(txContext context.Context, accountId uuid.UUID, requestKey string, contentHash string, bookingId uuid.UUID) error {
	_, err := db.Exec(txContext, "insert into booking.request_keys (account_id, request_key, content_hash, booking_id, created_at) values (?, ?, ?, ?, ?)",
		accountId, requestKey, contentHash, bookingId, date.Now(txContext))

	return err
}

func removeOldRequestKeys(ctx context.Context) error {
	deleteResult, err := db.Exec(ctx, "delete from booking.request_keys where created_at <= ?", date.Now(ctx).Add(-REQUEST_KEY_RETENTION))
	if err != nil {
		return err
	}
	removedCount, err := deleteResult.RowsAffected()
	slog.InfoContext(ctx, "old request keys removed", "removed_count", removedCount)

	return err
}
