package notification

import (
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"log/slog"
	"time"

	"go.laravel.com/crypt"
	"go.laravel.com/date"
	"go.laravel.com/queue"
	"go.laravel.com/sms"
)

// TextMessage is one SMS. It is not sent after ExpiresAt, however long the
// queue or the provider takes.
type TextMessage struct {
	PhoneNumber string
	MessageText string
	ExpiresAt   time.Time
}

// QueueTextMessage hands an SMS to the queue workers, so the caller does not
// wait for the provider. Inside a database transaction, it waits for the
// commit.
func QueueTextMessage(ctx context.Context, textMessage TextMessage) error {
	messageJson, err := json.Marshal(textMessage)
	if err != nil {
		return err
	}
	encryptedMessage, err := crypt.EncryptString(ctx, string(messageJson))
	if err != nil {
		return err
	}

	_, err = queue.Dispatch(ctx, sendTextMessage{
		EncryptedMessage: encryptedMessage,
		RetrySeconds:     int64(textMessage.ExpiresAt.Sub(date.Now(ctx)).Seconds()),
	})

	return err
}

// sendTextMessage holds the whole message encrypted: jobs and failed jobs stay
// readable in the database, and a message can hold a sign-in code.
type sendTextMessage struct {
	EncryptedMessage string
	RetrySeconds     int64
}

func (sendTextMessage) JobName() string { return "notification.send_text_message" }

func (sendJob sendTextMessage) JobOptions() queue.Options {
	return queue.Options{
		RetryFor: time.Duration(max(sendJob.RetrySeconds, 1)) * time.Second,
		Backoff:  []time.Duration{5 * time.Second, 15 * time.Second, 30 * time.Second},
		Timeout:  20 * time.Second,
	}
}

func (sendJob sendTextMessage) Handle(ctx context.Context) error {
	messageJson, err := crypt.DecryptString(ctx, sendJob.EncryptedMessage)
	if err != nil {
		return queue.Fail(fmt.Errorf("reading a queued text message: %w", err))
	}
	var textMessage TextMessage
	if err := json.Unmarshal([]byte(messageJson), &textMessage); err != nil {
		return queue.Fail(errors.New("a queued text message is not valid JSON"))
	}

	if !date.Now(ctx).Before(textMessage.ExpiresAt) {
		slog.WarnContext(ctx, "text message not sent: it expired while waiting", "expired_at", textMessage.ExpiresAt)

		return nil
	}

	err = sms.To(textMessage.PhoneNumber).Send(ctx, textMessage.MessageText)
	if rejectedError, isRejected := errors.AsType[*sms.RejectedError](err); isRejected && rejectedError.Permanent() {
		return queue.Fail(err)
	}

	return err
}
