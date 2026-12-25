package customer_test

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log/slog"
	"maps"
	"net/http"
	"slices"
	"strings"
	"sync"
	"testing"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/customer"
	"app/identity"
	"app/tests"
	"app/tests/contract"
)

const (
	ADDRESSES_PATH = "/v1/me/addresses"
	FIRST_PHONE    = "+84901234567"
	SECOND_PHONE   = "+84387654321"
	UNKNOWN_ID     = "01938b6e-ffff-7000-8000-000000000001"
)

type jsonBody = map[string]any

func TestAddressIsSavedAndRead(t *testing.T) {
	client := newCustomerClient(t)

	createResponse := client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated)

	contract.AssertMatchesSchema(t, "Address", createResponse.Body)
	savedAddress := decodeBody(t, createResponse)
	for fieldName, wantValue := range withField(withField(makeAddress(), "province_name", "Thành phố Hồ Chí Minh"), "ward_name", "Phường Sài Gòn") {
		if savedAddress[fieldName] != wantValue {
			t.Errorf("%s: got %v, want %v", fieldName, savedAddress[fieldName], wantValue)
		}
	}
	readResponse := client.GetJSON(addressPath(savedAddress)).AssertOK()
	contract.AssertMatchesSchema(t, "Address", readResponse.Body)
	if readResponse.Body != createResponse.Body {
		t.Errorf("created %s\nread    %s", createResponse.Body, readResponse.Body)
	}
}

func TestOnlyRequiredFields(t *testing.T) {
	client := newCustomerClient(t)
	shortAddress := makeAddress()
	delete(shortAddress, "note")
	delete(shortAddress, "property_type_id")

	client.PostJSON(ADDRESSES_PATH, shortAddress).AssertStatus(http.StatusCreated).AssertJSONPath("note", nil).AssertJSONPath("property_type_id", nil)

	for _, fieldName := range []string{"name", "contact_name", "contact_phone_number", "province_code", "ward_code", "street", "latitude", "longitude"} {
		missingField := maps.Clone(shortAddress)
		delete(missingField, fieldName)
		for _, brokenAddress := range []jsonBody{missingField, withField(shortAddress, fieldName, nil)} {
			assertInvalidField(t, client.PostJSON(ADDRESSES_PATH, brokenAddress), fieldName)
		}
	}
	client.AssertDatabaseCount("customer.addresses", 1)
}

func TestValuesOfEachField(t *testing.T) {
	client := newCustomerClient(t)
	savedAddress := decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated))

	validValues := map[string][]any{
		"name":                 {"Ễ", strings.Repeat("ễ", 50)},
		"contact_name":         {strings.Repeat("ễ", 100)},
		"street":               {strings.Repeat("ễ", 200)},
		"note":                 {strings.Repeat("ễ", 500), "Cổng sau\nTầng 3", nil},
		"contact_phone_number": {"+84387654321"},
		"property_type_id":     {"house", nil},
	}
	for fieldName, fieldValues := range validValues {
		for _, fieldValue := range fieldValues {
			client.PostJSON(ADDRESSES_PATH, withField(makeAddress(), fieldName, fieldValue)).AssertStatus(http.StatusCreated).AssertJSONPath(fieldName, fieldValue)
			client.PatchJSON(addressPath(savedAddress), jsonBody{fieldName: fieldValue}).AssertOK().AssertJSONPath(fieldName, fieldValue)
		}
	}

	addressBefore := client.GetJSON(addressPath(savedAddress)).AssertOK().Body
	executeSql(t, client, "delete from customer.addresses where id <> ?", savedAddress["id"])
	invalidValues := map[string][]any{
		"name":                 {"", "   ", strings.Repeat("ễ", 51), "An\u0000", "An\nBình", 5},
		"contact_name":         {"", strings.Repeat("ễ", 101), "An\nBình"},
		"street":               {"", strings.Repeat("ễ", 201), "12\u0007"},
		"note":                 {"", "  ", strings.Repeat("ễ", 501), "Tầng\u00003", 5},
		"contact_phone_number": {"", "0901234567", "+14155552671", "+84abcdefghi", "+842838221234", 84901234567},
		"province_code":        {"", "7", "790", "ab", 79},
		"ward_code":            {"", "2674", "267400", "abcde", 26740},
		"latitude":             {"north", 90.1, -91},
		"longitude":            {"east", 180.1, -181},
		"property_type_id":     {"", "Căn hộ", strings.Repeat("a", 51), 5},
	}
	for fieldName, fieldValues := range invalidValues {
		for _, fieldValue := range fieldValues {
			assertInvalidField(t, client.PostJSON(ADDRESSES_PATH, withField(makeAddress(), fieldName, fieldValue)), fieldName)
			changeBody := jsonBody{fieldName: fieldValue}
			switch fieldName {
			case "latitude":
				changeBody["longitude"] = 106.7
			case "longitude":
				changeBody["latitude"] = 10.7
			}
			assertInvalidField(t, client.PatchJSON(addressPath(savedAddress), changeBody), fieldName)
		}
	}
	if addressAfter := client.GetJSON(addressPath(savedAddress)).Body; addressAfter != addressBefore {
		t.Errorf("the address changed:\n%s\n%s", addressBefore, addressAfter)
	}
	client.AssertDatabaseCount("customer.addresses", 1)
}

func TestSpacesAroundTextsAreRemoved(t *testing.T) {
	client := newCustomerClient(t)

	client.PostJSON(ADDRESSES_PATH, withField(makeAddress(), "name", "  "+strings.Repeat("ễ", 50)+" ")).
		AssertStatus(http.StatusCreated).AssertJSONPath("name", strings.Repeat("ễ", 50))
}

func TestCodesAndMapPointAreChecked(t *testing.T) {
	client := newCustomerClient(t)
	savedAddress := decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated))
	addressBefore := client.GetJSON(addressPath(savedAddress)).Body

	for caseName, refusedCase := range map[string]struct {
		changedFields jsonBody
		fieldName     string
		refusalCode   string
	}{
		"unknown province":       {jsonBody{"province_code": "99", "ward_code": "26740"}, "province_code", "unknown"},
		"unknown ward":           {jsonBody{"ward_code": "99999"}, "ward_code", "not_in_province"},
		"ward of other province": {jsonBody{"ward_code": "00004"}, "ward_code", "not_in_province"},
		"unknown property type":  {jsonBody{"property_type_id": "castle"}, "property_type_id", "unknown"},
		"swapped point":          {jsonBody{"latitude": 106.7, "longitude": 10.7}, "", ""},
		"point in Bangkok":       {jsonBody{"latitude": 13.75, "longitude": 100.5}, "latitude", "outside_vietnam"},
		"point zero":             {jsonBody{"latitude": 0, "longitude": 0}, "latitude", "outside_vietnam"},
	} {
		t.Log(caseName)
		newAddress := makeAddress()
		maps.Copy(newAddress, refusedCase.changedFields)
		for _, refusedResponse := range []*webtest.Response{client.PostJSON(ADDRESSES_PATH, newAddress), client.PatchJSON(addressPath(savedAddress), refusedCase.changedFields)} {
			if refusedCase.fieldName == "" {
				assertInvalidField(t, refusedResponse, "latitude")
			} else {
				contract.AssertFieldProblem(t, refusedResponse, refusedCase.fieldName, refusedCase.refusalCode)
			}
		}
	}
	if addressAfter := client.GetJSON(addressPath(savedAddress)).Body; addressAfter != addressBefore {
		t.Errorf("the address changed:\n%s\n%s", addressBefore, addressAfter)
	}
	client.AssertDatabaseCount("customer.addresses", 1)

	for placeName, mapPoint := range map[string][2]float64{
		"Lũng Cú": {23.36, 105.32}, "Cà Mau": {8.6, 104.72}, "Phú Quốc": {10.22, 103.96}, "Côn Đảo": {8.69, 106.6},
		"A Pa Chải": {22.4, 102.14}, "Hoàng Sa": {16.53, 111.61}, "Trường Sa": {8.64, 111.92}, "Bạch Long Vĩ": {20.13, 107.73},
	} {
		t.Log(placeName)
		client.PatchJSON(addressPath(savedAddress), jsonBody{"latitude": mapPoint[0], "longitude": mapPoint[1]}).AssertOK().
			AssertJSONPath("latitude", mapPoint[0]).AssertJSONPath("longitude", mapPoint[1])
	}
}

func TestMessagesFollowTheLanguage(t *testing.T) {
	client := newCustomerClient(t)
	wrongWard := withField(makeAddress(), "ward_code", "00004")

	for languageCode, wantMessage := range map[string]string{
		"vi": "Hãy chọn phường, xã thuộc tỉnh, thành phố này",
		"en": "Choose a ward of this province",
		"fr": "Hãy chọn phường, xã thuộc tỉnh, thành phố này",
	} {
		client.WithHeader("Accept-Language", languageCode).PostJSON(ADDRESSES_PATH, wrongWard).
			AssertJSONPath("errors.0.message", wantMessage).AssertJSONPath("detail", wantMessage)
	}
}

func TestOnlySentFieldsChange(t *testing.T) {
	client := newCustomerClient(t)
	wantAddress := decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated))
	savedPath := addressPath(wantAddress)

	for _, changeStep := range []jsonBody{
		{"note": "Bấm chuông số 3"},
		{"note": nil},
		{"property_type_id": nil},
		{"latitude": 10.78, "longitude": 106.7},
		{"name": "Văn phòng", "contact_name": "Trần Thị Bình", "contact_phone_number": SECOND_PHONE, "street": "1 Lê Duẩn"},
	} {
		changeResponse := client.PatchJSON(savedPath, changeStep).AssertOK()
		contract.AssertMatchesSchema(t, "Address", changeResponse.Body)
		maps.Copy(wantAddress, changeStep)
		for _, gotAddress := range []jsonBody{decodeBody(t, changeResponse), decodeBody(t, client.GetJSON(savedPath))} {
			if !maps.Equal(gotAddress, wantAddress) {
				t.Errorf("after %v\nwant %v\ngot  %v", changeStep, wantAddress, gotAddress)
			}
		}
	}

	for _, brokenChange := range []jsonBody{{}, {"id": UNKNOWN_ID, "province_name": "Hà Nội"}, {"latitude": 10.7}, {"longitude": 106.7}} {
		contract.AssertProblem(t, client.PatchJSON(savedPath, brokenChange), http.StatusBadRequest, "bad_request")
	}
	if gotAddress := decodeBody(t, client.GetJSON(savedPath)); !maps.Equal(gotAddress, wantAddress) {
		t.Errorf("want %v\ngot  %v", wantAddress, gotAddress)
	}
}

func TestNewProvinceNeedsItsWard(t *testing.T) {
	client := newCustomerClient(t)
	savedPath := addressPath(decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress())))

	contract.AssertFieldProblem(t, client.PatchJSON(savedPath, jsonBody{"province_code": "01"}), "ward_code", "not_in_province")
	client.GetJSON(savedPath).AssertJSONPath("province_code", "79")

	client.PatchJSON(savedPath, jsonBody{"province_code": "01", "ward_code": "00004"}).AssertOK().
		AssertJSONPath("province_name", "Thành phố Hà Nội").AssertJSONPath("ward_name", "Phường Ba Đình")
}

func TestForeignAddressIsNotFound(t *testing.T) {
	ownClient := newCustomerClient(t)
	savedAddress := decodeBody(t, ownClient.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated))
	addressBefore := ownClient.GetJSON(addressPath(savedAddress)).Body
	otherClient := tests.SignIn(t, ownClient.WithToken(""), SECOND_PHONE)

	for _, notFoundPath := range []string{addressPath(savedAddress), ADDRESSES_PATH + "/" + UNKNOWN_ID, ADDRESSES_PATH + "/1"} {
		for _, foreignResponse := range []*webtest.Response{
			otherClient.GetJSON(notFoundPath), otherClient.PatchJSON(notFoundPath, jsonBody{"note": "Mine"}), otherClient.DeleteJSON(notFoundPath, nil),
		} {
			contract.AssertProblem(t, foreignResponse, http.StatusNotFound, "not_found")
		}
	}
	otherClient.GetJSON(ADDRESSES_PATH).AssertOK().AssertJSONPath("items", []any{})
	if addressAfter := ownClient.GetJSON(addressPath(savedAddress)).Body; addressAfter != addressBefore {
		t.Errorf("the address changed:\n%s\n%s", addressBefore, addressAfter)
	}
}

func TestDeletedAddressIsGone(t *testing.T) {
	client := newCustomerClient(t)
	savedPath := addressPath(decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress())))
	otherPath := addressPath(decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress())))

	client.DeleteJSON(savedPath, nil).AssertStatus(http.StatusNoContent)

	client.GetJSON(savedPath).AssertStatus(http.StatusNotFound)
	client.DeleteJSON(savedPath, nil).AssertStatus(http.StatusNotFound)
	client.GetJSON(otherPath).AssertOK()
}

func TestListIsNewestFirst(t *testing.T) {
	client := newCustomerClient(t)
	contract.AssertMatchesSchema(t, "AddressList", client.GetJSON(ADDRESSES_PATH).AssertOK().Body)

	// All at the same moment, so the order cannot depend on the time alone.
	client.FreezeSecond()
	var savedNames []string
	for addressIndex := range 5 {
		savedNames = append([]string{fmt.Sprint("Address ", addressIndex)}, savedNames...)
		client.PostJSON(ADDRESSES_PATH, withField(makeAddress(), "name", savedNames[0])).AssertStatus(http.StatusCreated)
	}

	var listedNames []string
	nextPath := ADDRESSES_PATH + "?limit=2"
	for pageCount := 1; nextPath != ""; pageCount++ {
		listResponse := client.GetJSON(nextPath).AssertOK()
		contract.AssertMatchesSchema(t, "AddressList", listResponse.Body)
		for _, listedAddress := range tests.ReadField[[]jsonBody](t, listResponse, "items") {
			listedNames = append(listedNames, listedAddress["name"].(string))
			if listedAddress["ward_name"] != "Phường Sài Gòn" {
				t.Errorf("ward_name is %v", listedAddress["ward_name"])
			}
		}
		nextPath = ""
		if nextCursor := tests.ReadField[*string](t, listResponse, "next_cursor"); nextCursor != nil && pageCount < 5 {
			nextPath = ADDRESSES_PATH + "?limit=2&cursor=" + *nextCursor
		}
	}
	if !slices.Equal(listedNames, savedNames) {
		t.Errorf("got %v, want %v", listedNames, savedNames)
	}
	contract.AssertProblem(t, client.GetJSON(ADDRESSES_PATH+"?q=nha"), http.StatusBadRequest, "bad_request")
}

func TestTwentyAddressesAtMost(t *testing.T) {
	client := newCustomerClient(t)
	fillAddresses(t, client, customer.MAXIMUM_ADDRESSES-1)
	lastPath := addressPath(decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated)))

	contract.AssertProblem(t, client.WithHeader("Accept-Language", "en").PostJSON(ADDRESSES_PATH, makeAddress()), http.StatusConflict, "too_many_addresses")
	client.PatchJSON(lastPath, jsonBody{"name": "Still changeable"}).AssertOK()
	tests.SignIn(t, client.WithToken(""), SECOND_PHONE).PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated)

	client.DeleteJSON(lastPath, nil).AssertStatus(http.StatusNoContent)
	client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated)
}

func TestLimitHoldsForParallelRequests(t *testing.T) {
	client := prepareClient(t, tests.NewWithOwnDatabase(t))
	fillAddresses(t, client, customer.MAXIMUM_ADDRESSES-1)
	// Slow inserts, so that without a lock every request counts before the first one is saved.
	executeSql(t, client, `create function wait_a_moment() returns trigger language plpgsql as 'begin perform pg_sleep(0.3); return new; end'`)
	executeSql(t, client, "create trigger slow_insert before insert on customer.addresses for each row execute function wait_a_moment()")

	answerStatuses := make([]int, 6)
	var waitGroup sync.WaitGroup
	for requestIndex := range answerStatuses {
		waitGroup.Go(func() { answerStatuses[requestIndex] = client.PostJSON(ADDRESSES_PATH, makeAddress()).Status })
	}
	waitGroup.Wait()

	slices.Sort(answerStatuses)
	if !slices.Equal(answerStatuses, []int{201, 409, 409, 409, 409, 409}) {
		t.Errorf("got %v", answerStatuses)
	}
	client.AssertDatabaseCount("customer.addresses", customer.MAXIMUM_ADDRESSES)
}

func TestDeletedAccountHasNoAddresses(t *testing.T) {
	client := newCustomerClient(t)
	otherClient := tests.SignIn(t, client.WithToken(""), SECOND_PHONE)
	otherPath := addressPath(decodeBody(t, otherClient.PostJSON(ADDRESSES_PATH, makeAddress())))
	fillAddresses(t, client, 3)

	client.DeleteJSON("/v1/me", nil).AssertStatus(http.StatusNoContent)

	client.AssertDatabaseCount("customer.addresses", 1)
	otherClient.GetJSON(otherPath).AssertOK()
}

func TestAccountDeletedEventRemovesAddresses(t *testing.T) {
	client := newCustomerClient(t)
	fillAddresses(t, client, 2)
	accountId, err := db.SelectOne[uuid.UUID](client.Context(), "select id from identity.accounts")
	if err != nil {
		t.Fatal(err)
	}

	if err := event.Dispatch(client.Context(), identity.AccountDeleted{AccountId: uuid.New()}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("customer.addresses", 2)
	if err := event.Dispatch(client.Context(), identity.AccountDeleted{AccountId: accountId}); err != nil {
		t.Fatal(err)
	}
	client.AssertDatabaseCount("customer.addresses", 0)
}

func TestNothingIsSavedForDeletedAccount(t *testing.T) {
	client := newCustomerClient(t)
	executeSql(t, client, "update identity.accounts set deleted_at = now()")

	err := db.Transaction(client.Context(), func(txContext context.Context) error {
		return identity.LockActiveAccount(txContext, uuid.New())
	})
	if err == nil {
		t.Error("an unknown account was locked")
	}
	accountId, err := db.SelectOne[uuid.UUID](client.Context(), "select id from identity.accounts")
	if err != nil {
		t.Fatal(err)
	}
	if err := identity.LockActiveAccount(client.Context(), accountId); err == nil {
		t.Error("a deleted account was locked")
	}
}

func TestEveryEndpointNeedsToken(t *testing.T) {
	client := newCustomerClient(t)
	savedPath := addressPath(decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress())))
	anonymousClient := client.WithToken("")

	for _, anonymousResponse := range []*webtest.Response{
		anonymousClient.GetJSON(ADDRESSES_PATH), anonymousClient.PostJSON(ADDRESSES_PATH, makeAddress()),
		anonymousClient.GetJSON(savedPath), anonymousClient.PatchJSON(savedPath, jsonBody{"note": nil}), anonymousClient.DeleteJSON(savedPath, nil),
	} {
		contract.AssertProblem(t, anonymousResponse, http.StatusUnauthorized, "unauthenticated")
	}
	client.AssertDatabaseCount("customer.addresses", 1)
}

func TestLogHasNoPersonalData(t *testing.T) {
	var logOutput bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logOutput, &slog.HandlerOptions{Level: slog.LevelDebug})))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	client := newCustomerClient(t)

	savedPath := addressPath(decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress())))
	client.PatchJSON(savedPath, jsonBody{"street": "1 Lê Duẩn"}).AssertOK()
	client.PostJSON(ADDRESSES_PATH, withField(makeAddress(), "ward_code", "00004"))
	client.PostJSON(ADDRESSES_PATH, withField(makeAddress(), "name", strings.Repeat("a", 51)))

	for _, personalText := range []string{"Nguyễn Huệ", "Lê Duẩn", "Nguyễn Văn An", SECOND_PHONE, "Cổng sau"} {
		if strings.Contains(logOutput.String(), personalText) {
			t.Errorf("%q is in the log:\n%s", personalText, logOutput.String())
		}
	}
}

func TestOtherModulesReadAddresses(t *testing.T) {
	client := newCustomerClient(t)
	savedAddress := decodeBody(t, client.PostJSON(ADDRESSES_PATH, makeAddress()))
	addressId := uuid.MustParse(savedAddress["id"].(string))
	accountId, err := db.SelectOne[uuid.UUID](client.Context(), "select id from identity.accounts")
	if err != nil {
		t.Fatal(err)
	}

	foundAddress, err := customer.FindAddress(client.Context(), accountId, addressId)
	if err != nil {
		t.Fatal(err)
	}
	if foundAddress.Street != "12 Nguyễn Huệ" || foundAddress.ProvinceName != "Thành phố Hồ Chí Minh" || foundAddress.WardName != "Phường Sài Gòn" ||
		*foundAddress.Note != "Cổng sau, tầng 3" || foundAddress.ContactName != "Nguyễn Văn An" || foundAddress.ContactPhoneNumber != SECOND_PHONE ||
		foundAddress.Latitude != 10.774 || foundAddress.Longitude != 106.7038 || foundAddress.ProvinceCode != "79" || foundAddress.WardCode != "26740" {
		t.Errorf("got %+v", foundAddress)
	}
	if _, err := customer.FindAddress(client.Context(), uuid.New(), addressId); !db.IsNotFound(err) {
		t.Errorf("foreign address: got error %v", err)
	}
}

func newCustomerClient(t testing.TB) *laraveltest.Client {
	t.Helper()

	return prepareClient(t, tests.New(t))
}

// prepareClient loads wards and property types, and signs in.
func prepareClient(t testing.TB, client *laraveltest.Client) *laraveltest.Client {
	t.Helper()

	client.Command("geo:load").AssertSuccessful()
	client.Command("catalog:load-examples").AssertSuccessful()

	return tests.SignIn(t, client, FIRST_PHONE)
}

func makeAddress() jsonBody {
	return jsonBody{
		"name": "Nhà riêng", "contact_name": "Nguyễn Văn An", "contact_phone_number": SECOND_PHONE,
		"province_code": "79", "ward_code": "26740", "street": "12 Nguyễn Huệ", "note": "Cổng sau, tầng 3",
		"latitude": 10.774, "longitude": 106.7038, "property_type_id": "apartment",
	}
}

func withField(originalBody jsonBody, fieldName string, fieldValue any) jsonBody {
	changedBody := maps.Clone(originalBody)
	changedBody[fieldName] = fieldValue

	return changedBody
}

func addressPath(savedAddress jsonBody) string {
	return fmt.Sprintf("%s/%s", ADDRESSES_PATH, savedAddress["id"])
}

func fillAddresses(t testing.TB, client *laraveltest.Client, addressCount int) {
	t.Helper()

	for range addressCount {
		client.PostJSON(ADDRESSES_PATH, makeAddress()).AssertStatus(http.StatusCreated)
	}
}

func assertInvalidField(t testing.TB, problemResponse *webtest.Response, fieldName string) {
	t.Helper()

	contract.AssertProblem(t, problemResponse, http.StatusBadRequest, "bad_request")
	problemResponse.AssertJSONPath("errors.0.field", fieldName)
}

func decodeBody(t testing.TB, jsonResponse *webtest.Response) jsonBody {
	t.Helper()

	var responseBody jsonBody
	if err := json.Unmarshal([]byte(jsonResponse.Body), &responseBody); err != nil {
		t.Fatal(err)
	}

	return responseBody
}

func executeSql(t testing.TB, client *laraveltest.Client, sqlText string, sqlArguments ...any) {
	t.Helper()

	if _, err := db.Exec(client.Context(), sqlText, sqlArguments...); err != nil {
		t.Fatal(err)
	}
}
