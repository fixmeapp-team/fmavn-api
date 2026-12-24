package notification_test

import (
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/smstest"

	"app/notification"
	"app/tests"
)

// Without TELNYX_KEY, the Telnyx sender fails before it calls anyone, like a
// provider that is down.
var withFailingSender = laraveltest.Env(map[string]string{"SMS_SENDER": "telnyx", "SMS_FROM": "FixMeApp"})

func TestFailedTextIsRetriedUntilItExpires(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database"), withFailingSender).FreezeSecond()
	queueMessage(t, client, 3*time.Minute)

	client.Command("queue:work --once")
	client.AssertDatabaseCount("jobs", 1).AssertDatabaseEmpty("failed_jobs")

	client.Travel(5 * time.Second)
	client.Command("queue:work --once")
	client.AssertDatabaseCount("jobs", 1).AssertDatabaseEmpty("failed_jobs")

	// The provider works again, but too late.
	sentTexts := smstest.New(client)
	client.Travel(3 * time.Minute)
	client.Command("queue:work --stop-when-empty")
	sentTexts.AssertNothingSent()
	client.AssertDatabaseCount("jobs", 0)
}

func TestRetriedTextArrivesInTime(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database"), withFailingSender).FreezeSecond()
	queueMessage(t, client, 3*time.Minute)
	client.Command("queue:work --once")

	sentTexts := smstest.New(client)
	client.Travel(5 * time.Second)
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	sentTexts.AssertSentTimes(1)
}

func TestTextThatWaitedTooLongIsNotSent(t *testing.T) {
	client := tests.New(t, laraveltest.Queue("database")).FreezeSecond()
	sentTexts := smstest.New(client)
	queueMessage(t, client, 3*time.Minute)

	client.Travel(3 * time.Minute)
	client.Command("queue:work --stop-when-empty")
	sentTexts.AssertNothingSent()
	client.AssertDatabaseCount("jobs", 0)
}

func queueMessage(t testing.TB, client *laraveltest.Client, validTime time.Duration) {
	t.Helper()

	err := notification.QueueTextMessage(client.Context(), notification.TextMessage{
		PhoneNumber: "+84901234567",
		MessageText: "FixMeApp: 123456",
		ExpiresAt:   client.Now().Add(validTime),
	})
	if err != nil {
		t.Fatal(err)
	}
}

func TestExpiredTextIsNotSentAtAll(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	sentTexts := smstest.New(client)

	queueMessage(t, client, 0)

	sentTexts.AssertNothingSent()
}
