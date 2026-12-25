package booking_test

import (
	"encoding/json"
	"errors"
	"fmt"
	"maps"
	"net/http"
	"reflect"
	"testing"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
)

const (
	BOOKINGS_PATH = "/v1/bookings"
	FIRST_PHONE   = "+84901234567"
	SECOND_PHONE  = "+84387654321"
	UNKNOWN_ID    = "01938b6e-ffff-7000-8000-000000000001"

	// Rows of example_catalog.sql.
	APARTMENT_OPTION = "01938b6e-0001-7000-8000-000000000001" // 200,000, 120 minutes
	HIDDEN_OPTION    = "01938b6e-0001-7000-8000-000000000004"
	REPAIR_OPTION    = "01938b6e-0001-7000-8000-000000000005" // 150,001, only in province 79
	IRONING_ADD_ON   = "01938b6e-0002-7000-8000-000000000001" // 50,000, 60 minutes, at most 3
	TOOLS_ADD_ON     = "01938b6e-0002-7000-8000-000000000002" // 30,000
)

type jsonBody = map[string]any

// Times in the tests are Vietnamese. "Now" is Thursday, 10:00.
var testNow = parseVietnamTime("2026-12-24 10:00")

// customerClient is a signed-in customer with a saved address.
type customerClient struct {
	*laraveltest.Client
	addressId string
}

func newBookingClient(t testing.TB) customerClient {
	t.Helper()

	return prepareClient(t, tests.New(t))
}

func prepareClient(t testing.TB, client *laraveltest.Client) customerClient {
	t.Helper()

	client.Command("geo:load").AssertSuccessful()
	client.Command("catalog:load-examples").AssertSuccessful()

	return signInCustomer(t, client.TravelTo(testNow), FIRST_PHONE)
}

func signInCustomer(t testing.TB, client *laraveltest.Client, phoneNumber string) customerClient {
	t.Helper()

	signedClient := tests.SignIn(t, client.WithToken(""), phoneNumber)

	return customerClient{Client: signedClient, addressId: saveAddress(t, signedClient, "79", "26740")}
}

func saveAddress(t testing.TB, client *laraveltest.Client, provinceCode string, wardCode string) string {
	t.Helper()

	return tests.ReadField[string](t, client.PostJSON("/v1/me/addresses", jsonBody{
		"name": "Nhà riêng", "contact_name": "Nguyễn Văn An", "contact_phone_number": SECOND_PHONE, "province_code": provinceCode, "ward_code": wardCode,
		"street": "12 Nguyễn Huệ", "note": "Cổng sau", "latitude": 10.774, "longitude": 106.7038,
	}).AssertStatus(http.StatusCreated), "id")
}

// makeOrder books the apartment option for Friday, 09:00: 200,000.
func (customer customerClient) makeOrder(changedFields jsonBody) jsonBody {
	newOrder := jsonBody{
		"service_id": "cleaning", "option_id": APARTMENT_OPTION, "address_id": customer.addressId, "scheduled_at": formatTime("2026-12-25 09:00"),
		"payment_method": "cash", "expected_total": 200_000, "currency": "VND",
	}
	maps.Copy(newOrder, changedFields)

	return newOrder
}

func (customer customerClient) sendOrder(requestKey string, newOrder jsonBody) *webtest.Response {
	return customer.WithHeader("Idempotency-Key", requestKey).PostJSON(BOOKINGS_PATH, newOrder)
}

// book sends an order that must succeed, with a key of its own.
func (customer customerClient) book(t testing.TB, changedFields jsonBody) *webtest.Response {
	t.Helper()

	return customer.sendOrder(uuid.New().String(), customer.makeOrder(changedFields)).AssertStatus(http.StatusCreated)
}

func parseVietnamTime(timeText string) time.Time {
	parsedTime, err := time.Parse("2006-01-02 15:04 -0700", timeText+" +0700")
	if err != nil {
		panic(err)
	}

	return parsedTime
}

func formatTime(timeText string) string {
	return parseVietnamTime(timeText).UTC().Format(time.RFC3339)
}

func executeSql(t testing.TB, client *laraveltest.Client, sqlText string, sqlArguments ...any) {
	t.Helper()

	if _, err := db.Exec(client.Context(), sqlText, sqlArguments...); err != nil {
		t.Fatal(err)
	}
}

func assertCount(t testing.TB, client *laraveltest.Client, wantCount int, sqlText string, sqlArguments ...any) {
	t.Helper()

	foundCount, err := db.SelectOne[int](client.Context(), "select count(*) from "+sqlText, sqlArguments...)
	if err != nil {
		t.Fatal(err)
	}
	if foundCount != wantCount {
		t.Errorf("%s: %d rows, want %d", fmt.Sprintf("%s %v", sqlText, sqlArguments), foundCount, wantCount)
	}
}

// assertSameBody ignores the order of the fields: names by language come in any
// order.
func assertSameBody(t testing.TB, gotResponse *webtest.Response, wantResponse *webtest.Response) {
	t.Helper()

	var gotBody, wantBody jsonBody
	if err := errors.Join(json.Unmarshal([]byte(gotResponse.Body), &gotBody), json.Unmarshal([]byte(wantResponse.Body), &wantBody)); err != nil {
		t.Fatal(err)
	}
	if !reflect.DeepEqual(gotBody, wantBody) {
		t.Errorf("got  %s\nwant %s", gotResponse.Body, wantResponse.Body)
	}
}
