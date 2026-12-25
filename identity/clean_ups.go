package identity

import (
	"context"
	"log/slog"
	"time"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/schedule"
)

const (
	// ENDED_SESSION_RETENTION keeps an ended session long enough to look into a
	// complaint.
	ENDED_SESSION_RETENTION = 30 * 24 * time.Hour

	// OTP_CODE_RETENTION only has to be longer than the hour that the limit per
	// phone number looks back.
	OTP_CODE_RETENTION = 24 * time.Hour
)

// scheduleCleanUps runs at night in Vietnam. Times are UTC.
func scheduleCleanUps(ctx context.Context, appSchedule *schedule.Schedule) {
	appSchedule.Call("identity.remove-ended-sessions", removeEndedSessions).DailyAt("19:10")
	appSchedule.Call("identity.remove-old-otp-codes", removeOldOtpCodes).DailyAt("19:20")
	appSchedule.Call("identity.remove-personal-data", removePersonalData).DailyAt("19:30")
}

// removeEndedSessions also removes the used refresh tokens of these sessions.
func removeEndedSessions(ctx context.Context) error {
	removeBefore := date.Now(ctx).Add(-ENDED_SESSION_RETENTION)
	deleteResult, err := db.Exec(ctx, "delete from identity.sessions where expires_at < ? or revoked_at < ?", removeBefore, removeBefore)
	if err != nil {
		return err
	}
	removedCount, err := deleteResult.RowsAffected()
	slog.InfoContext(ctx, "ended sessions removed", "removed_count", removedCount)

	return err
}

func removeOldOtpCodes(ctx context.Context) error {
	deleteResult, err := db.Exec(ctx, "delete from identity.otp_codes where created_at < ?", date.Now(ctx).Add(-OTP_CODE_RETENTION))
	if err != nil {
		return err
	}
	removedCount, err := deleteResult.RowsAffected()
	slog.InfoContext(ctx, "old sign-in codes removed", "removed_count", removedCount)

	return err
}
