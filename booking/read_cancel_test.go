package booking_test

import (
	"fmt"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/eventtest"
	"go.laravel.com/webtest"

	"app/booking"
	"app/identity"
	"app/tests"
	"app/tests/contract"
)

var otherStatuses = []string{"assigned", "in_progress", "confirming", "completed", "canceled"}

func (customer customerClient) cancel(bookingPath string, cancelReason any) *webtest.Response {
	return customer.PostJSON(bookingPath+"/cancel", jsonBody{"reason": cancelReason})
}

// setStatus skips the rules, for statuses that no endpoint can reach yet.
func setStatus(t testing.TB, customer customerClient, bookingPath string, newStatus string) {
	t.Helper()

	bookingId := strings.TrimPrefix(bookingPath, BOOKINGS_PATH+"/")
	if newStatus == "canceled" {
		executeSql(t, customer.Client, "update booking.bookings set status = 'canceled', canceled_at = now(), canceled_by = 'customer' where id = ?", bookingId)
	} else {
		executeSql(t, customer.Client, "update booking.bookings set status = ? where id = ?", newStatus, bookingId)
	}
}

func makePath(t testing.TB, bookingResponse *webtest.Response) string {
	t.Helper()

	return BOOKINGS_PATH + "/" + tests.ReadField[string](t, bookingResponse, "id")
}

func listCodes(t testing.TB, customer customerClient, queryText string) []string {
	t.Helper()

	listResponse := customer.GetJSON(BOOKINGS_PATH + queryText).AssertOK()
	contract.AssertMatchesSchema(t, "BookingList", listResponse.Body)
	bookingCodes := []string{}
	for _, listItem := range tests.ReadField[[]jsonBody](t, listResponse, "items") {
		bookingCodes = append(bookingCodes, listItem["code"].(string))
	}

	return bookingCodes
}

func TestReadBooking(t *testing.T) {
	customer := newBookingClient(t)
	createdResponse := customer.book(t, jsonBody{"note": "Nhà có mèo", "add_ons": []jsonBody{{"add_on_id": TOOLS_ADD_ON, "quantity": 1}}, "expected_total": 230_000})

	readResponse := customer.GetJSON(makePath(t, createdResponse)).AssertOK()

	contract.AssertMatchesSchema(t, "Booking", readResponse.Body)
	assertSameBody(t, readResponse, createdResponse)
	for _, unknownId := range []string{UNKNOWN_ID, "abc", "FMA-2612-0001"} {
		contract.AssertProblem(t, customer.GetJSON(BOOKINGS_PATH+"/"+unknownId), http.StatusNotFound, "not_found")
		contract.AssertProblem(t, customer.cancel(BOOKINGS_PATH+"/"+unknownId, "Bận"), http.StatusNotFound, "not_found")
	}
}

func TestForeignBookingIsNotFound(t *testing.T) {
	customer := newBookingClient(t)
	bookingPath := makePath(t, customer.book(t, nil))
	otherCustomer := signInCustomer(t, customer.Client, SECOND_PHONE)

	contract.AssertProblem(t, otherCustomer.GetJSON(bookingPath), http.StatusNotFound, "not_found")
	contract.AssertProblem(t, otherCustomer.cancel(bookingPath, "Bận"), http.StatusNotFound, "not_found")
	if foreignCodes := listCodes(t, otherCustomer, ""); len(foreignCodes) != 0 {
		t.Errorf("got %v", foreignCodes)
	}
	customer.GetJSON(bookingPath).AssertJSONPath("status", "new")
}

func TestListNewestFirst(t *testing.T) {
	customer := newBookingClient(t)
	if noCodes := listCodes(t, customer, ""); len(noCodes) != 0 {
		t.Errorf("got %v", noCodes)
	}
	// The clock of the tests stands still, so the first five have equal times.
	for range 5 {
		customer.book(t, nil)
	}
	customer.TravelTo(testNow.Add(time.Minute))
	customer.book(t, nil)
	wantCodes := []string{"FMA-2612-0006", "FMA-2612-0005", "FMA-2612-0004", "FMA-2612-0003", "FMA-2612-0002", "FMA-2612-0001"}

	if foundCodes := listCodes(t, customer, ""); !slices.Equal(foundCodes, wantCodes) {
		t.Errorf("got %v", foundCodes)
	}
	var pagedCodes []string
	queryText := "?limit=2"
	for {
		pagedCodes = append(pagedCodes, listCodes(t, customer, queryText)...)
		pageResponse := customer.GetJSON(BOOKINGS_PATH + queryText)
		if !tests.ReadField[bool](t, pageResponse, "has_more") {
			break
		}
		queryText = "?limit=2&cursor=" + url.QueryEscape(tests.ReadField[string](t, pageResponse, "next_cursor"))
	}
	if !slices.Equal(pagedCodes, wantCodes) {
		t.Errorf("got %v", pagedCodes)
	}
}

func TestListShowsTheLinesOfEachBooking(t *testing.T) {
	customer := newBookingClient(t)
	firstResponse := customer.book(t, nil)
	secondResponse := customer.book(t, jsonBody{"add_ons": []jsonBody{{"add_on_id": TOOLS_ADD_ON, "quantity": 1}}, "expected_total": 230_000})

	listItems := tests.ReadField[[]jsonBody](t, customer.GetJSON(BOOKINGS_PATH).AssertOK(), "items")

	for itemIndex, wantResponse := range []*webtest.Response{secondResponse, firstResponse} {
		if gotLines, wantLines := fmt.Sprint(listItems[itemIndex]["lines"]), fmt.Sprint(tests.ReadField[any](t, wantResponse, "lines")); gotLines != wantLines {
			t.Errorf("got %s, want %s", gotLines, wantLines)
		}
	}
}

func TestFilterByStatus(t *testing.T) {
	customer := newBookingClient(t)
	customer.book(t, nil)
	for _, otherStatus := range otherStatuses {
		setStatus(t, customer, makePath(t, customer.book(t, nil)), otherStatus)
	}

	for filterText, wantCodes := range map[string][]string{
		"new":                {"FMA-2612-0001"},
		"assigned":           {"FMA-2612-0002"},
		"new,canceled":       {"FMA-2612-0006", "FMA-2612-0001"},
		"completed,assigned": {"FMA-2612-0005", "FMA-2612-0002"},
	} {
		if foundCodes := listCodes(t, customer, "?filter[status]="+filterText); !slices.Equal(foundCodes, wantCodes) {
			t.Errorf("%s: got %v, want %v", filterText, foundCodes, wantCodes)
		}
	}
	for _, brokenQuery := range []string{"filter[status]=", "filter[status]=open", "filter[status]=new,", "filter[status]=new,open", "filter[status]=NEW", "filter[service]=a", "sort=code"} {
		contract.AssertProblem(t, customer.GetJSON(BOOKINGS_PATH+"?"+brokenQuery), http.StatusBadRequest, "bad_request")
	}
}

func TestCancelNewBooking(t *testing.T) {
	customer := newBookingClient(t)
	bookingPath := makePath(t, customer.book(t, nil))
	dispatchedEvents := eventtest.New(customer.Client)
	customer.TravelTo(testNow.Add(time.Minute))

	canceledResponse := customer.cancel(bookingPath, "Tôi bận\nviệc đột xuất").AssertOK()

	contract.AssertMatchesSchema(t, "Booking", canceledResponse.Body)
	canceledResponse.AssertJSONPath("status", "canceled").AssertJSONPath("canceled_by", "customer").
		AssertJSONPath("canceled_at", formatTime("2026-12-24 10:01")).AssertJSONPath("cancel_reason", "Tôi bận\nviệc đột xuất")
	assertSameBody(t, customer.GetJSON(bookingPath), canceledResponse)
	bookingId := uuid.MustParse(tests.ReadField[string](t, canceledResponse, "id"))
	assertCount(t, customer.Client, 1, `booking.status_changes where booking_id = ? and from_status = 'new' and to_status = 'canceled'
		and changed_by = 'customer' and account_id is not null and reason = ? and created_at = ?`, bookingId, "Tôi bận\nviệc đột xuất", testNow.Add(time.Minute))
	dispatchedEvents.AssertDispatched(func(changeEvent booking.BookingStatusChanged) bool {
		return changeEvent == booking.BookingStatusChanged{BookingId: bookingId, FromStatus: booking.NEW_STATUS, ToStatus: booking.CANCELED_STATUS}
	})

	for languageCode, wantDetail := range map[string]string{"vi": "Đơn này không thể hủy nữa", "en": "This booking can no longer be canceled"} {
		repeatedResponse := customer.WithHeader("Accept-Language", languageCode).PostJSON(bookingPath+"/cancel", jsonBody{"reason": "Again"})
		contract.AssertProblem(t, repeatedResponse, http.StatusConflict, "invalid_state")
		repeatedResponse.AssertJSONPath("detail", wantDetail)
	}
	assertSameBody(t, customer.GetJSON(bookingPath), canceledResponse)
}

func TestCancelNeedsReason(t *testing.T) {
	customer := newBookingClient(t)
	bookingPath := makePath(t, customer.book(t, nil))

	for _, brokenReason := range []any{nil, "", "  ", 5, strings.Repeat("ễ", 501), "a\u0000"} {
		contract.AssertProblem(t, customer.cancel(bookingPath, brokenReason), http.StatusBadRequest, "bad_request")
	}
	contract.AssertProblem(t, customer.PostJSON(bookingPath+"/cancel", jsonBody{}), http.StatusBadRequest, "bad_request")
	customer.GetJSON(bookingPath).AssertJSONPath("status", "new")
	customer.cancel(bookingPath, strings.Repeat("ễ", 500)).AssertOK()
}

func TestOnlyNewBookingsCanBeCanceled(t *testing.T) {
	customer := newBookingClient(t)

	for _, otherStatus := range otherStatuses {
		bookingPath := makePath(t, customer.book(t, nil))
		setStatus(t, customer, bookingPath, otherStatus)
		bookingBefore := customer.GetJSON(bookingPath)

		contract.AssertProblem(t, customer.cancel(bookingPath, "Bận"), http.StatusConflict, "invalid_state")
		assertSameBody(t, customer.GetJSON(bookingPath), bookingBefore)
	}
	assertCount(t, customer.Client, 0, "booking.status_changes where from_status is not null")
}

func TestCancelAtTheSameMoment(t *testing.T) {
	customer := prepareClient(t, tests.NewWithOwnDatabase(t))
	// Slow updates, so that without a lock every request reads "new" first.
	executeSql(t, customer.Client, `create function wait_a_moment() returns trigger language plpgsql as 'begin perform pg_sleep(0.3); return new; end'`)
	executeSql(t, customer.Client, "create trigger slow_update before update on booking.bookings for each row execute function wait_a_moment()")
	bookingPath := makePath(t, customer.book(t, nil))

	statusCounts := map[int]int{}
	for _, cancelResponse := range sendTogether(3, func(requestIndex int) *webtest.Response {
		return customer.cancel(bookingPath, fmt.Sprintf("Reason %d", requestIndex))
	}) {
		statusCounts[cancelResponse.Status]++
	}
	if statusCounts[http.StatusOK] != 1 || statusCounts[http.StatusConflict] != 2 {
		t.Errorf("got %v", statusCounts)
	}
	assertCount(t, customer.Client, 1, "booking.status_changes where to_status = 'canceled'")

	// A partner takes the job: the change is not saved yet when the customer cancels.
	takenPath := makePath(t, customer.book(t, nil))
	partnerIsDone := make(chan struct{})
	go func() {
		defer close(partnerIsDone)
		setStatus(t, customer, takenPath, "assigned")
	}()
	time.Sleep(100 * time.Millisecond)
	contract.AssertProblem(t, customer.cancel(takenPath, "Bận"), http.StatusConflict, "invalid_state")
	<-partnerIsDone
	customer.GetJSON(takenPath).AssertJSONPath("status", "assigned")
}

func TestDeletedAccountLeavesNoOpenBookings(t *testing.T) {
	customer := newBookingClient(t)
	bookingPaths := map[string]string{"new": makePath(t, customer.book(t, nil))}
	for _, otherStatus := range otherStatuses {
		bookingPaths[otherStatus] = makePath(t, customer.book(t, nil))
		setStatus(t, customer, bookingPaths[otherStatus], otherStatus)
	}
	otherCustomer := signInCustomer(t, customer.Client, SECOND_PHONE)
	otherPath := makePath(t, otherCustomer.book(t, nil))
	accountId, err := db.SelectOne[uuid.UUID](customer.Context(), "select account_id from booking.bookings where code = 'FMA-2612-0001'")
	if err != nil {
		t.Fatal(err)
	}

	if err := event.Dispatch(customer.Context(), identity.AccountDeleted{AccountId: accountId}); err != nil {
		t.Fatal(err)
	}

	for oldStatus, bookingPath := range bookingPaths {
		readResponse := customer.GetJSON(bookingPath)
		contract.AssertMatchesSchema(t, "Booking", readResponse.Body)
		switch oldStatus {
		case "completed":
			readResponse.AssertJSONPath("status", "completed").AssertJSONPath("canceled_by", nil)
		case "canceled":
			readResponse.AssertJSONPath("canceled_by", "customer")
		default:
			readResponse.AssertJSONPath("status", "canceled").AssertJSONPath("canceled_by", "system").AssertJSONPath("cancel_reason", "Tài khoản đã bị xóa")
		}
	}
	assertCount(t, customer.Client, 4, "booking.status_changes where to_status = 'canceled' and changed_by = 'system' and account_id is null and reason = 'account_deleted'")
	otherCustomer.GetJSON(otherPath).AssertJSONPath("status", "new")
}

func TestPersonalDataIsRemovedInTime(t *testing.T) {
	customer := newBookingClient(t)
	otherPath := func() string {
		otherCustomer := signInCustomer(t, customer.Client, SECOND_PHONE)

		return makePath(t, otherCustomer.book(t, jsonBody{"note": "Stays"}))
	}()
	canceledPath := makePath(t, customer.book(t, jsonBody{"note": "Nhà có mèo"}))
	customer.cancel(canceledPath, "Gọi số 0901234567").AssertOK()
	customer.book(t, jsonBody{"note": "Nhà có mèo"})
	customer.DeleteJSON("/v1/me", nil).AssertStatus(http.StatusNoContent)

	const PERSONAL_ROWS = `booking.bookings where note = 'Nhà có mèo' and contact_name is not null and contact_phone_number is not null
		and street is not null and address_note is not null and latitude is not null and longitude is not null`
	runRemoval := func(passedTime time.Duration) {
		customer.TravelTo(testNow.Add(passedTime))
		if err := booking.RemovePersonalData(customer.Context()); err != nil {
			t.Fatal(err)
		}
	}
	runRemoval(identity.PERSONAL_DATA_RETENTION - time.Second)
	assertCount(t, customer.Client, 2, PERSONAL_ROWS)

	runRemoval(identity.PERSONAL_DATA_RETENTION)
	runRemoval(identity.PERSONAL_DATA_RETENTION + time.Hour)
	assertCount(t, customer.Client, 2, `booking.bookings where note is null and contact_name is null and contact_phone_number is null and street is null
		and address_note is null and latitude is null and longitude is null and cancel_reason is null and personal_data_removed_at = ?
		and service_id = 'cleaning' and province_name = 'Thành phố Hồ Chí Minh' and ward_name = 'Phường Sài Gòn' and total = 200000 and scheduled_at = ?`,
		testNow.Add(identity.PERSONAL_DATA_RETENTION), parseVietnamTime("2026-12-25 09:00"))
	assertCount(t, customer.Client, 0, "booking.status_changes where reason like '%0901234567%'")
	assertCount(t, customer.Client, 1, "booking.status_changes where reason = 'account_deleted'")
	assertCount(t, customer.Client, 1, "booking.bookings where note = 'Stays' and contact_name is not null and id = ?", strings.TrimPrefix(otherPath, BOOKINGS_PATH+"/"))
}

func TestReadingNeedsToken(t *testing.T) {
	customer := newBookingClient(t)
	bookingPath := makePath(t, customer.book(t, nil))
	strangerClient := customerClient{Client: customer.WithToken("")}

	for _, refusedResponse := range []*webtest.Response{strangerClient.GetJSON(BOOKINGS_PATH), strangerClient.GetJSON(bookingPath), strangerClient.cancel(bookingPath, "Bận")} {
		contract.AssertProblem(t, refusedResponse, http.StatusUnauthorized, "unauthenticated")
	}
}
