package booking_test

import (
	"bytes"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	"go.laravel.com/eventtest"

	"app/booking"
	"app/tests"
	"app/tests/contract"
)

func cancelMissedStarts(t testing.TB, customer customerClient) {
	t.Helper()

	if err := booking.CancelMissedStarts(customer.Context()); err != nil {
		t.Error(err)
	}
}

// signInAgain is for tests that travel past the life of an access token.
func (customer customerClient) signInAgain(t testing.TB) customerClient {
	t.Helper()

	return customerClient{Client: tests.SignIn(t, customer.WithToken(""), FIRST_PHONE), addressId: customer.addressId}
}

func TestMissedStartIsCanceled(t *testing.T) {
	customer := newBookingClient(t)
	bookingPath := makePath(t, customer.book(t, nil))
	laterPath := makePath(t, customer.book(t, jsonBody{"scheduled_at": formatTime("2026-12-25 09:01")}))
	dispatchedEvents := eventtest.New(customer.Client)

	customer.TravelTo(parseVietnamTime("2026-12-25 09:00").Add(-time.Second))
	cancelMissedStarts(t, customer)
	customer = customer.signInAgain(t)
	customer.GetJSON(bookingPath).AssertJSONPath("status", "new")

	customer.TravelTo(parseVietnamTime("2026-12-25 09:00"))
	cancelMissedStarts(t, customer)
	cancelMissedStarts(t, customer)

	canceledResponse := customer.GetJSON(bookingPath).AssertOK()
	contract.AssertMatchesSchema(t, "Booking", canceledResponse.Body)
	canceledResponse.AssertJSONPath("status", "canceled").AssertJSONPath("canceled_by", "system").
		AssertJSONPath("canceled_at", formatTime("2026-12-25 09:00")).AssertJSONPath("cancel_reason", "Không tìm được đối tác trước giờ bắt đầu")
	customer.WithHeader("Accept-Language", "en").GetJSON(bookingPath).AssertJSONPath("cancel_reason", "No partner was found before the start time")
	customer.GetJSON(laterPath).AssertJSONPath("status", "new")
	assertCount(t, customer.Client, 1, "booking.status_changes where to_status = 'canceled' and changed_by = 'system' and reason = 'no_partner' and account_id is null")
	dispatchedEvents.AssertDispatched(func(changeEvent booking.BookingStatusChanged) bool {
		return changeEvent.ToStatus == booking.CANCELED_STATUS
	})
	contract.AssertProblem(t, customer.cancel(bookingPath, "Bận"), http.StatusConflict, "invalid_state")
}

func TestOtherStatusesAreNeverMissed(t *testing.T) {
	customer := newBookingClient(t)
	for _, otherStatus := range otherStatuses {
		setStatus(t, customer, makePath(t, customer.book(t, nil)), otherStatus)
	}

	customer.TravelTo(testNow.Add(48 * time.Hour))
	cancelMissedStarts(t, customer)

	assertCount(t, customer.Client, 0, "booking.status_changes where from_status is not null")
	for _, otherStatus := range otherStatuses {
		assertCount(t, customer.Client, 1, "booking.bookings where status = ?", otherStatus)
	}
}

// fillBookings copies the only booking, more often than the API allows. Many
// share a start time.
func fillBookings(t testing.TB, customer customerClient, copyCount int) {
	t.Helper()

	executeSql(t, customer.Client, `
		insert into booking.bookings (id, account_id, code, status, service_id, service_name, option_id, option_name, scheduled_at, contact_name,
			contact_phone_number, province_code, province_name, ward_code, ward_name, street, latitude, longitude, payment_method, total, created_at, updated_at)
		select gen_random_uuid(), account_id, 'COPY-' || copy_number, status, service_id, service_name, option_id, option_name,
			scheduled_at + copy_number / 150 * interval '1 minute', contact_name, contact_phone_number, province_code, province_name, ward_code,
			ward_name, street, latitude, longitude, payment_method, total, created_at, updated_at
		from booking.bookings, generate_series(1, ?::int) copy_number`, copyCount)
}

func TestAllMissedStartsAfterPause(t *testing.T) {
	customer := newBookingClient(t)
	customer.book(t, nil)
	fillBookings(t, customer, 3*booking.MISSED_START_GROUP-1)

	customer.TravelTo(testNow.Add(48 * time.Hour))
	cancelMissedStarts(t, customer)

	assertCount(t, customer.Client, 3*booking.MISSED_START_GROUP, "booking.bookings where status = 'canceled'")
	assertCount(t, customer.Client, 3*booking.MISSED_START_GROUP, "booking.status_changes where to_status = 'canceled'")
}

func TestOneFailureLeavesTheOthers(t *testing.T) {
	var logOutput bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logOutput, nil)))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	customer := newBookingClient(t)
	customer.book(t, nil)
	fillBookings(t, customer, booking.MISSED_START_GROUP+5)
	executeSql(t, customer.Client, "alter table booking.bookings add constraint refuse_one check (code <> 'FMA-2612-0001' or status = 'new')")

	customer.TravelTo(testNow.Add(48 * time.Hour))
	if err := booking.CancelMissedStarts(customer.Context()); err == nil {
		t.Error("the failure is not reported")
	}

	assertCount(t, customer.Client, booking.MISSED_START_GROUP+5, "booking.bookings where status = 'canceled'")
	assertCount(t, customer.Client, 1, "booking.bookings where status = 'new'")
	if !strings.Contains(logOutput.String(), "canceling a booking without a partner failed") {
		t.Errorf("not in the log:\n%s", logOutput.String())
	}

	executeSql(t, customer.Client, "alter table booking.bookings drop constraint refuse_one")
	cancelMissedStarts(t, customer)
	assertCount(t, customer.Client, 0, "booking.bookings where status = 'new'")
}

func TestMissedStartsAtTheSameMoment(t *testing.T) {
	customer := prepareClient(t, tests.NewWithOwnDatabase(t))
	takenPath := makePath(t, customer.book(t, nil))
	fillBookings(t, customer, 20)
	customer.TravelTo(testNow.Add(48 * time.Hour))
	// Slow updates, so that both runs read the same bookings first.
	executeSql(t, customer.Client, `create function wait_a_moment() returns trigger language plpgsql as 'begin perform pg_sleep(0.05); return new; end'`)
	executeSql(t, customer.Client, "create trigger slow_update before update on booking.bookings for each row execute function wait_a_moment()")

	// A partner takes one: the change is not saved yet when the runs read it.
	var waitGroup sync.WaitGroup
	waitGroup.Go(func() { setStatus(t, customer, takenPath, "assigned") })
	time.Sleep(20 * time.Millisecond)
	for range 2 {
		waitGroup.Go(func() { cancelMissedStarts(t, customer) })
	}
	waitGroup.Wait()

	assertCount(t, customer.Client, 1, "booking.bookings where status = 'assigned' and code = 'FMA-2612-0001'")
	assertCount(t, customer.Client, 20, "booking.bookings where status = 'canceled'")
	assertCount(t, customer.Client, 20, "booking.status_changes where to_status = 'canceled'")
}

func TestBookingTasksAreScheduled(t *testing.T) {
	scheduleList := tests.New(t).Command("schedule:list").AssertSuccessful().Stdout

	for _, taskPattern := range []string{
		`booking\.cancel-missed-starts +\* \* \* \* \* `, `booking\.remove-old-request-keys +40 19 \* \* \*`, `booking\.remove-personal-data +50 19 \* \* \*`,
	} {
		if !regexp.MustCompile(taskPattern).MatchString(scheduleList) {
			t.Errorf("%s is not in:\n%s", taskPattern, scheduleList)
		}
	}
}
