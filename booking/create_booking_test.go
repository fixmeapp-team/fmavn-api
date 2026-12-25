package booking_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"reflect"
	"slices"
	"strings"
	"sync"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/eventtest"
	"go.laravel.com/webtest"

	"app/booking"
	"app/tests"
	"app/tests/contract"
)

const FIRST_KEY = "3f1c9a52-6b7e-4f0e-9d0a-2c7b8e1f4a60"

func TestBookingHasPriceAddressAndNumber(t *testing.T) {
	customer := newBookingClient(t)
	dispatchedEvents := eventtest.New(customer.Client)
	addOnChoices := []jsonBody{{"add_on_id": TOOLS_ADD_ON, "quantity": 1}, {"add_on_id": IRONING_ADD_ON, "quantity": 1}}
	eveningStart := formatTime("2026-12-25 18:30")

	bookingResponse := customer.book(t, jsonBody{"add_ons": addOnChoices, "scheduled_at": eveningStart, "expected_total": 300_000, "note": "Nhà có mèo\nGọi trước"})

	contract.AssertMatchesSchema(t, "Booking", bookingResponse.Body)
	bookingResponse.
		AssertJSONPath("code", "FMA-2612-0001").AssertJSONPath("status", "new").
		AssertJSONPath("service_name.en", "House cleaning").AssertJSONPath("option_name.vi", "2 giờ").
		AssertJSONPath("scheduled_at", eveningStart).AssertJSONPath("working_minutes", 180).
		AssertJSONPath("note", "Nhà có mèo\nGọi trước").AssertJSONPath("payment_method", "cash").AssertJSONPath("canceled_at", nil).
		AssertJSONPath("address", jsonBody{
			"contact_name": "Nguyễn Văn An", "contact_phone_number": SECOND_PHONE, "province_code": "79", "province_name": "Thành phố Hồ Chí Minh",
			"ward_code": "26740", "ward_name": "Phường Sài Gòn", "street": "12 Nguyễn Huệ", "note": "Cổng sau", "latitude": 10.774, "longitude": 106.7038,
		})
	priceResponse := customer.PostJSON("/v1/services/cleaning/price", jsonBody{"option_id": APARTMENT_OPTION, "add_ons": addOnChoices, "province_code": "79", "scheduled_at": eveningStart}).AssertOK()
	for _, fieldName := range []string{"lines", "total", "working_minutes", "currency"} {
		if bookedValue, pricedValue := tests.ReadField[any](t, bookingResponse, fieldName), tests.ReadField[any](t, priceResponse, fieldName); !reflect.DeepEqual(bookedValue, pricedValue) {
			t.Errorf("%s: booked %v, price %v", fieldName, bookedValue, pricedValue)
		}
	}

	bookingId := uuid.MustParse(tests.ReadField[string](t, bookingResponse, "id"))
	dispatchedEvents.AssertDispatched(func(createdEvent booking.BookingCreated) bool { return createdEvent.BookingId == bookingId })
	assertCount(t, customer.Client, 1, "booking.status_changes where booking_id = ? and from_status is null and to_status = 'new' and changed_by = 'customer'", bookingId)
	assertCount(t, customer.Client, 1, "booking.price_lines where line_number = 2 and add_on_id = ?", TOOLS_ADD_ON)
	assertCount(t, customer.Client, 1, "booking.price_lines where line_number = 3 and add_on_id = ?", IRONING_ADD_ON)
	assertCount(t, customer.Client, 2, "booking.price_lines where add_on_id is null")
}

func TestRepeatedRequestReturnsTheFirstBooking(t *testing.T) {
	customer := newBookingClient(t)
	newOrder := customer.makeOrder(jsonBody{"scheduled_at": "2026-12-25T02:00:00.123456789Z"})
	firstResponse := customer.sendOrder(FIRST_KEY, newOrder).AssertStatus(http.StatusCreated)

	// The same moment in another zone, and a price that changed in between.
	executeSql(t, customer.Client, "update catalog.service_options set price = 1")
	newOrder["scheduled_at"] = "2026-12-25T09:00:00.123456789+07:00"
	repeatedResponse := customer.sendOrder(FIRST_KEY, newOrder).AssertStatus(http.StatusCreated)

	assertSameBody(t, repeatedResponse, firstResponse)
	assertCount(t, customer.Client, 1, "booking.bookings")

	for fieldName, otherValue := range map[string]any{
		"scheduled_at": formatTime("2026-12-25 10:00"), "note": "Other", "expected_total": 1, "add_ons": []jsonBody{{"add_on_id": TOOLS_ADD_ON, "quantity": 1}},
	} {
		contract.AssertProblem(t, customer.sendOrder(FIRST_KEY, customer.makeOrder(jsonBody{fieldName: otherValue})), http.StatusConflict, "idempotency_key_reused")
	}
	assertCount(t, customer.Client, 1, "booking.bookings")
}

func TestKeyBelongsToOneCustomer(t *testing.T) {
	firstCustomer := newBookingClient(t)
	secondCustomer := signInCustomer(t, firstCustomer.Client, SECOND_PHONE)

	firstId := tests.ReadField[string](t, firstCustomer.sendOrder(FIRST_KEY, firstCustomer.makeOrder(nil)).AssertStatus(http.StatusCreated), "id")
	secondId := tests.ReadField[string](t, secondCustomer.sendOrder(FIRST_KEY, secondCustomer.makeOrder(nil)).AssertStatus(http.StatusCreated), "id")

	if firstId == secondId {
		t.Error("two customers share a booking")
	}
}

func TestKeyIsKeptForOneDay(t *testing.T) {
	customer := newBookingClient(t)
	laterOrder := jsonBody{"scheduled_at": formatTime("2026-12-28 09:00")}
	firstResponse := customer.sendOrder(FIRST_KEY, customer.makeOrder(laterOrder)).AssertStatus(http.StatusCreated)

	removeOldKeys := func() {
		if err := booking.RemoveOldRequestKeys(customer.Context()); err != nil {
			t.Fatal(err)
		}
	}
	customer.TravelTo(testNow.Add(24*time.Hour - time.Minute))
	removeOldKeys()
	lateCustomer := customerClient{Client: tests.SignIn(t, customer.WithToken(""), FIRST_PHONE), addressId: customer.addressId}
	assertSameBody(t, lateCustomer.sendOrder(FIRST_KEY, customer.makeOrder(laterOrder)).AssertStatus(http.StatusCreated), firstResponse)

	customer.TravelTo(testNow.Add(24*time.Hour + time.Second))
	lateCustomer.sendOrder(FIRST_KEY, customer.makeOrder(jsonBody{"scheduled_at": formatTime("2026-12-28 10:00")})).AssertStatus(http.StatusCreated).
		AssertJSONPath("code", "FMA-2612-0002")
	assertCount(t, customer.Client, 1, "booking.request_keys")

	customer.TravelTo(testNow.Add(49 * time.Hour))
	removeOldKeys()
	assertCount(t, customer.Client, 0, "booking.request_keys")
	assertCount(t, customer.Client, 2, "booking.bookings")
}

func TestKeyIsRequired(t *testing.T) {
	customer := newBookingClient(t)

	contract.AssertProblem(t, customer.PostJSON(BOOKINGS_PATH, customer.makeOrder(nil)), http.StatusBadRequest, "bad_request")
	for _, brokenKey := range []string{"", "1234567", strings.Repeat("a", 129), "with space", "khóa-của-tôi", "12345678;"} {
		refusedResponse := customer.sendOrder(brokenKey, customer.makeOrder(nil))
		contract.AssertProblem(t, refusedResponse, http.StatusBadRequest, "bad_request")
		refusedResponse.AssertJSONPath("errors.0.field", "Idempotency-Key")
	}
	assertCount(t, customer.Client, 0, "booking.bookings")
	for _, goodKey := range []string{"12345678", strings.Repeat("a", 128)} {
		customer.sendOrder(goodKey, customer.makeOrder(nil)).AssertStatus(http.StatusCreated)
	}
}

func TestChangedPriceIsRefused(t *testing.T) {
	customer := newBookingClient(t)
	executeSql(t, customer.Client, "update catalog.service_options set price = 1230000 where id = ?", APARTMENT_OPTION)

	for languageCode, wantDetail := range map[string]string{"vi": "Giá hiện tại là 1.230.000 ₫", "en": "The price is now 1,230,000 ₫"} {
		refusedResponse := customerClient{customer.WithHeader("Accept-Language", languageCode), customer.addressId}.sendOrder(FIRST_KEY, customer.makeOrder(nil))
		contract.AssertProblem(t, refusedResponse, http.StatusConflict, "price_changed")
		contract.AssertMatchesSchema(t, "BookingConflict", refusedResponse.Body)
		refusedResponse.AssertJSONPath("detail", wantDetail).AssertJSONPath("price.total", 1_230_000).AssertJSONPath("price.lines.0.unit_price", 1_230_000)
	}
	// A total that is too high is refused as well.
	contract.AssertProblem(t, customer.sendOrder(FIRST_KEY, customer.makeOrder(jsonBody{"expected_total": 1_230_001})), http.StatusConflict, "price_changed")
	assertCount(t, customer.Client, 0, "booking.bookings")
	assertCount(t, customer.Client, 0, "booking.request_keys")

	customer.sendOrder(FIRST_KEY, customer.makeOrder(jsonBody{"expected_total": 1_230_000})).AssertStatus(http.StatusCreated).
		AssertJSONPath("total", 1_230_000).AssertJSONPath("code", "FMA-2612-0001")
}

func TestChoicesThatCannotBeBooked(t *testing.T) {
	customer := newBookingClient(t)
	otherCustomer := signInCustomer(t, customer.Client, SECOND_PHONE)
	hanoiAddress := saveAddress(t, customer.Client, "01", "00004")
	hueAddress := saveAddress(t, customer.Client, "01", "00004")
	customer.DeleteJSON("/v1/me/addresses/"+hueAddress, nil).AssertStatus(http.StatusNoContent)

	for caseName, refusalCase := range map[string]struct {
		changedFields jsonBody
		wantErrors    []string
	}{
		"foreign address":        {jsonBody{"address_id": otherCustomer.addressId}, []string{"address_id not_available"}},
		"unknown address":        {jsonBody{"address_id": UNKNOWN_ID}, []string{"address_id not_available"}},
		"deleted address":        {jsonBody{"address_id": hueAddress}, []string{"address_id not_available"}},
		"not offered there":      {jsonBody{"service_id": "repairs", "option_id": REPAIR_OPTION, "address_id": hanoiAddress}, []string{"address_id not_offered"}},
		"hidden service":         {jsonBody{"service_id": "gardening"}, []string{"service_id not_available"}},
		"unknown service":        {jsonBody{"service_id": "nothing"}, []string{"service_id not_available"}},
		"payment by momo":        {jsonBody{"payment_method": "momo"}, []string{"payment_method not_available"}},
		"payment by transfer":    {jsonBody{"payment_method": "bank_transfer"}, []string{"payment_method not_available"}},
		"hidden option":          {jsonBody{"option_id": HIDDEN_OPTION}, []string{"option_id not_available"}},
		"too early":              {jsonBody{"scheduled_at": formatTime("2026-12-24 11:59")}, []string{"scheduled_at too_early"}},
		"too late":               {jsonBody{"scheduled_at": formatTime("2027-01-01 09:00")}, []string{"scheduled_at too_late"}},
		"closed day":             {jsonBody{"service_id": "repairs", "option_id": REPAIR_OPTION, "scheduled_at": formatTime("2026-12-27 09:00")}, []string{"scheduled_at closed_day"}},
		"at night":               {jsonBody{"scheduled_at": formatTime("2026-12-25 21:00")}, []string{"scheduled_at outside_working_hours"}},
		"too many add-ons":       {jsonBody{"add_ons": []jsonBody{{"add_on_id": IRONING_ADD_ON, "quantity": 4}}}, []string{"add_ons.0.quantity too_many"}},
		"several problems":       {jsonBody{"service_id": "repairs", "address_id": hanoiAddress, "payment_method": "momo"}, []string{"option_id not_available", "address_id not_offered", "payment_method not_available"}},
		"no service, no address": {jsonBody{"service_id": "nothing", "address_id": UNKNOWN_ID}, []string{"service_id not_available", "address_id not_available"}},
	} {
		refusedResponse := customer.sendOrder(FIRST_KEY, customer.makeOrder(refusalCase.changedFields))
		contract.AssertProblem(t, refusedResponse, http.StatusUnprocessableEntity, "validation_failed")
		if foundErrors := describeErrors(t, refusedResponse); !slices.Equal(foundErrors, refusalCase.wantErrors) {
			t.Errorf("%s: got %v, want %v", caseName, foundErrors, refusalCase.wantErrors)
		}
	}
	assertCount(t, customer.Client, 0, "booking.bookings")
	assertCount(t, customer.Client, 0, "booking.number_counters")
	customer.WithHeader("Accept-Language", "en").WithHeader("Idempotency-Key", FIRST_KEY).PostJSON(BOOKINGS_PATH, customer.makeOrder(jsonBody{"payment_method": "momo"})).
		AssertJSONPath("errors.0.message", "Only cash is possible for now")
}

func TestBrokenBookingRequests(t *testing.T) {
	customer := newBookingClient(t)

	for fieldName, brokenValues := range map[string][]any{
		"service_id":     {nil, "", "Clean ing", strings.Repeat("a", 51), 5},
		"option_id":      {nil, "abc"},
		"address_id":     {nil, "abc"},
		"scheduled_at":   {nil, "2026-12-25 09:00"},
		"payment_method": {nil, "", "card"},
		"expected_total": {nil, -1, 1.5, "much"},
		"currency":       {nil, "USD"},
		"note":           {"", strings.Repeat("ễ", 1001), "a\u0000"},
		"add_ons":        {"none", slices.Repeat([]jsonBody{{"add_on_id": TOOLS_ADD_ON, "quantity": 1}}, 51)},
	} {
		for _, brokenValue := range brokenValues {
			refusedResponse := customer.sendOrder(FIRST_KEY, customer.makeOrder(jsonBody{fieldName: brokenValue}))
			contract.AssertProblem(t, refusedResponse, http.StatusBadRequest, "bad_request")
			refusedResponse.AssertJSONPath("errors.0.field", fieldName)
		}
	}
	contract.AssertProblem(t, customer.WithToken("").PostJSON(BOOKINGS_PATH, customer.makeOrder(nil)), http.StatusUnauthorized, "unauthenticated")
	assertCount(t, customer.Client, 0, "booking.bookings")

	customer.book(t, jsonBody{"note": strings.Repeat("ễ", 1000)})
	customer.book(t, jsonBody{"note": nil}).AssertJSONPath("note", nil)
}

func TestPricesFromAppsAreIgnored(t *testing.T) {
	customer := newBookingClient(t)

	customer.book(t, jsonBody{"total": 1, "price": 1, "lines": []jsonBody{}, "status": "completed", "code": "FMA-1", "province_code": "01"}).
		AssertJSONPath("total", 200_000).AssertJSONPath("status", "new").AssertJSONPath("code", "FMA-2612-0001").AssertJSONPath("address.province_code", "79")
}

func TestNumbersFollowTheVietnameseMonth(t *testing.T) {
	customer := newBookingClient(t)
	executeSql(t, customer.Client, "insert into booking.number_counters (month_code, last_number) values ('2612', 9998)")
	customer.book(t, nil).AssertJSONPath("code", "FMA-2612-9999")
	contractResponse := customer.book(t, nil).AssertJSONPath("code", "FMA-2612-10000")
	contract.AssertMatchesSchema(t, "Booking", contractResponse.Body)

	// 23:59 on 31 December in Vietnam, then midnight, which is 17:00 in UTC.
	for _, monthCase := range [][2]string{{"2026-12-31 23:59", "FMA-2612-10001"}, {"2027-01-01 00:00", "FMA-2701-0001"}} {
		customer.TravelTo(parseVietnamTime(monthCase[0]))
		lateCustomer := customerClient{Client: tests.SignIn(t, customer.WithToken(""), FIRST_PHONE), addressId: customer.addressId}
		lateCustomer.book(t, jsonBody{"scheduled_at": formatTime("2027-01-02 09:00")}).AssertJSONPath("code", monthCase[1])
	}
}

func TestLaterChangesLeaveTheBookingAlone(t *testing.T) {
	customer := newBookingClient(t)
	newOrder := customer.makeOrder(nil)
	firstResponse := customer.sendOrder(FIRST_KEY, newOrder).AssertStatus(http.StatusCreated)

	customer.PatchJSON("/v1/me/addresses/"+customer.addressId, jsonBody{"street": "1 Lê Duẩn", "contact_name": "Bình"}).AssertOK()
	executeSql(t, customer.Client, `update catalog.services set name = '{"vi": "Khác"}'`)
	executeSql(t, customer.Client, `update catalog.service_options set name = '{"vi": "Khác"}', price = 5, working_minutes = 5`)
	executeSql(t, customer.Client, "update geo.wards set full_name = 'Khác'")
	customer.DeleteJSON("/v1/me/addresses/"+customer.addressId, nil).AssertStatus(http.StatusNoContent)

	assertSameBody(t, customer.sendOrder(FIRST_KEY, newOrder).AssertStatus(http.StatusCreated), firstResponse)
}

func TestTenOpenBookingsAtMost(t *testing.T) {
	customer := newBookingClient(t)
	for range booking.MAXIMUM_OPEN_BOOKINGS {
		customer.book(t, nil)
	}

	contract.AssertProblem(t, customer.sendOrder(FIRST_KEY, customer.makeOrder(nil)), http.StatusConflict, "too_many_open_bookings")
	signInCustomer(t, customer.Client, SECOND_PHONE).book(t, nil)

	// Every status counts until the booking is over.
	for _, openStatus := range []string{"assigned", "in_progress", "confirming"} {
		executeSql(t, customer.Client, "update booking.bookings set status = ? where code = 'FMA-2612-0001'", openStatus)
		contract.AssertProblem(t, customer.sendOrder(FIRST_KEY, customer.makeOrder(nil)), http.StatusConflict, "too_many_open_bookings")
	}
	executeSql(t, customer.Client, "update booking.bookings set status = 'completed' where code = 'FMA-2612-0001'")
	customer.sendOrder(FIRST_KEY, customer.makeOrder(nil)).AssertStatus(http.StatusCreated)
	executeSql(t, customer.Client, "update booking.bookings set status = 'canceled', canceled_at = now(), canceled_by = 'customer' where code = 'FMA-2612-0002'")
	customer.book(t, nil)
}

func TestErrorWhileSavingLeavesNothing(t *testing.T) {
	customer := newBookingClient(t)
	executeSql(t, customer.Client, "alter table booking.request_keys add constraint refuse_everything check (request_key = '')")

	contract.AssertProblem(t, customer.sendOrder(FIRST_KEY, customer.makeOrder(nil)), http.StatusInternalServerError, "internal_error")
	for _, tableName := range []string{"bookings", "price_lines", "status_changes", "number_counters", "request_keys"} {
		assertCount(t, customer.Client, 0, "booking."+tableName)
	}

	executeSql(t, customer.Client, "alter table booking.request_keys drop constraint refuse_everything")
	customer.sendOrder(FIRST_KEY, customer.makeOrder(nil)).AssertStatus(http.StatusCreated).AssertJSONPath("code", "FMA-2612-0001")
}

func TestParallelRequests(t *testing.T) {
	customer := prepareClient(t, tests.NewWithOwnDatabase(t))
	// Slow inserts, so that without a lock every request looks before the first one is saved.
	executeSql(t, customer.Client, `create function wait_a_moment() returns trigger language plpgsql as 'begin perform pg_sleep(0.2); return new; end'`)
	executeSql(t, customer.Client, "create trigger slow_insert before insert on booking.bookings for each row execute function wait_a_moment()")

	sameKey := sendTogether(5, func(int) *webtest.Response { return customer.sendOrder(FIRST_KEY, customer.makeOrder(nil)) })
	for _, sameResponse := range sameKey {
		assertSameBody(t, sameResponse.AssertStatus(http.StatusCreated), sameKey[0])
	}
	assertCount(t, customer.Client, 1, "booking.bookings")

	for range booking.MAXIMUM_OPEN_BOOKINGS - 2 {
		customer.book(t, nil)
	}
	statusCounts := map[int]int{}
	for _, lastResponse := range sendTogether(4, func(int) *webtest.Response { return customer.sendOrder(uuid.New().String(), customer.makeOrder(nil)) }) {
		statusCounts[lastResponse.Status]++
	}
	if statusCounts[http.StatusCreated] != 1 || statusCounts[http.StatusConflict] != 3 {
		t.Errorf("one place was left, got %v", statusCounts)
	}
}

func TestParallelCustomersGetDifferentNumbers(t *testing.T) {
	firstCustomer := prepareClient(t, tests.NewWithOwnDatabase(t))
	customers := []customerClient{firstCustomer}
	for customerIndex := range 5 {
		customers = append(customers, signInCustomer(t, firstCustomer.Client, fmt.Sprintf("+8490000000%d", customerIndex)))
	}

	var bookingCodes []string
	for _, bookingResponse := range sendTogether(len(customers), func(customerIndex int) *webtest.Response {
		return customers[customerIndex].sendOrder(FIRST_KEY, customers[customerIndex].makeOrder(nil))
	}) {
		bookingCodes = append(bookingCodes, tests.ReadField[string](t, bookingResponse, "code"))
	}
	slices.Sort(bookingCodes)
	if !slices.Equal(bookingCodes, []string{"FMA-2612-0001", "FMA-2612-0002", "FMA-2612-0003", "FMA-2612-0004", "FMA-2612-0005", "FMA-2612-0006"}) {
		t.Errorf("got %v", bookingCodes)
	}
}

func TestLogHasNoPersonalData(t *testing.T) {
	var logOutput bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logOutput, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	customer := newBookingClient(t)

	customer.book(t, jsonBody{"note": "Nhà có mèo"})
	customer.sendOrder(FIRST_KEY, customer.makeOrder(jsonBody{"note": "Nhà có mèo", "expected_total": 1}))

	for _, personalText := range []string{"Nguyễn Huệ", "Nguyễn Văn An", SECOND_PHONE, "Cổng sau", "có mèo"} {
		if strings.Contains(logOutput.String(), personalText) {
			t.Errorf("%q is in the log:\n%s", personalText, logOutput.String())
		}
	}
}

func sendTogether(requestCount int, sendRequest func(requestIndex int) *webtest.Response) []*webtest.Response {
	receivedResponses := make([]*webtest.Response, requestCount)
	var waitGroup sync.WaitGroup
	for requestIndex := range requestCount {
		waitGroup.Go(func() { receivedResponses[requestIndex] = sendRequest(requestIndex) })
	}
	waitGroup.Wait()

	return receivedResponses
}

func describeErrors(t testing.TB, problemResponse *webtest.Response) []string {
	t.Helper()

	var problemBody struct {
		Errors []struct {
			Field string `json:"field"`
			Code  string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(problemResponse.Body), &problemBody); err != nil {
		t.Fatal(err)
	}
	var errorTexts []string
	for _, fieldError := range problemBody.Errors {
		errorTexts = append(errorTexts, fieldError.Field+" "+fieldError.Code)
	}

	return errorTexts
}
