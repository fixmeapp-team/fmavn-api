package catalog_test

import (
	"encoding/json"
	"fmt"
	"maps"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/catalog"
	"app/tests/contract"
)

// Rows of example_catalog.sql.
const (
	CLEANING_PRICE_PATH = "/v1/services/cleaning/price"
	REPAIRS_PRICE_PATH  = "/v1/services/repairs/price"

	APARTMENT_OPTION  = "01938b6e-0001-7000-8000-000000000001" // 200,000, 120 minutes
	HOUSE_OPTION      = "01938b6e-0001-7000-8000-000000000003" // 400,000, 240 minutes
	HIDDEN_OPTION     = "01938b6e-0001-7000-8000-000000000004"
	REPAIR_OPTION     = "01938b6e-0001-7000-8000-000000000005" // 150,001
	IRONING_ADD_ON    = "01938b6e-0002-7000-8000-000000000001" // 50,000, 60 minutes, at most 3
	TOOLS_ADD_ON      = "01938b6e-0002-7000-8000-000000000002" // 30,000
	HIDDEN_ADD_ON     = "01938b6e-0002-7000-8000-000000000003"
	EVENING_SURCHARGE = "01938b6e-0004-7000-8000-000000000001" // 18:00 to 21:00, 20,000
	UNKNOWN_ID        = "01938b6e-ffff-7000-8000-000000000001"
)

type jsonBody = map[string]any

// Times in the tests are Vietnamese. "Now" is Thursday, 10:00.
var testNow = parseVietnamTime("2026-12-24 10:00")

func TestPriceIsTheSumOfItsLines(t *testing.T) {
	client := newPriceClient(t)

	priceCases := map[string]struct {
		pricePath   string
		choiceBody  jsonBody
		wantLines   []string
		wantTotal   int64
		wantMinutes int
	}{
		"option only": {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 09:00"),
			[]string{"option 1x200000"}, 200_000, 120},
		"add-ons with quantity": {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 09:00", IRONING_ADD_ON, 2, TOOLS_ADD_ON, 1),
			[]string{"option 1x200000", "add_on 2x50000", "add_on 1x30000"}, 330_000, 240},
		"fixed surcharge": {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 19:00"),
			[]string{"option 1x200000", "surcharge 1x20000"}, 220_000, 120},
		// 10 % of the option only, not of the add-on.
		"percentage": {CLEANING_PRICE_PATH, makeChoice(HOUSE_OPTION, "2026-12-26 09:00", IRONING_ADD_ON, 1),
			[]string{"option 1x400000", "add_on 1x50000", "surcharge 1x40000"}, 490_000, 300},
		"other property type": {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-26 09:00"),
			[]string{"option 1x200000"}, 200_000, 120},
		"two surcharges": {CLEANING_PRICE_PATH, makeChoice(HOUSE_OPTION, "2026-12-26 18:00"),
			[]string{"option 1x400000", "surcharge 1x20000", "surcharge 1x40000"}, 460_000, 240},
		"other service": {REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-26 19:00"),
			[]string{"option 1x150001"}, 150_001, 0},
	}
	for caseName, priceCase := range priceCases {
		testResponse := client.PostJSON(priceCase.pricePath, priceCase.choiceBody).AssertOK()
		contract.AssertMatchesSchema(t, "ServicePrice", testResponse.Body)
		foundPrice := decodePrice(t, testResponse)
		var workingMinutes int
		if foundPrice.WorkingMinutes != nil {
			workingMinutes = *foundPrice.WorkingMinutes
		}
		if foundLines := describeLines(foundPrice); !slices.Equal(foundLines, priceCase.wantLines) || foundPrice.Total != priceCase.wantTotal || workingMinutes != priceCase.wantMinutes {
			t.Errorf("%s: got %v, total %d, %d minutes", caseName, foundLines, foundPrice.Total, workingMinutes)
		}
	}
	client.PostJSON(CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 19:00")).AssertJSONPath("lines.1.name.en", "Evening surcharge")
	client.PostJSON(REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-26 19:00")).AssertJSONPath("working_minutes", nil)
}

func TestFixedAmountAndPercentageInOneSurcharge(t *testing.T) {
	client := newPriceClient(t).TravelTo(parseVietnamTime("2027-02-04 10:00"))
	openAllDay(t, client)

	// 50,000 and 50 % from 5 to 10 February, both days included.
	totalCases := map[string]int64{
		"2027-02-04 23:58": 200_000, "2027-02-05 00:00": 350_000,
		"2027-02-10 23:58": 350_000, "2027-02-11 00:00": 200_000,
	}
	for startText, wantTotal := range totalCases {
		assertTotal(t, client, CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, startText), startText, wantTotal)
	}
}

func TestSurchargePeriodIncludesBothEnds(t *testing.T) {
	client := newPriceClient(t)
	openAllDay(t, client)

	totalCases := map[string]int64{
		"2026-12-25 17:59": 200_000, "2026-12-25 18:00": 220_000,
		"2026-12-25 21:00": 220_000, "2026-12-25 21:01": 200_000,
	}
	for startText, wantTotal := range totalCases {
		assertTotal(t, client, CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, startText), startText, wantTotal)
	}
}

func TestVietnameseDayCounts(t *testing.T) {
	client := newPriceClient(t)
	openAllDay(t, client)

	// 00:30 on Saturday in Vietnam is Friday in UTC, 00:30 on Monday is Sunday.
	totalCases := map[string]int64{"2026-12-26 00:30": 440_000, "2026-12-28 00:30": 400_000}
	for startText, wantTotal := range totalCases {
		assertTotal(t, client, CLEANING_PRICE_PATH, makeChoice(HOUSE_OPTION, startText), startText, wantTotal)
	}
}

func TestHalfDongRoundsUp(t *testing.T) {
	client := newPriceClient(t)
	updateRow(t, client, "catalog.surcharges", EVENING_SURCHARGE, db.Values{"service_id": "repairs", "fixed_amount": 0, "basis_points": 5000})
	assertTotal(t, client, REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-25 19:00"), "50 % of 150,001 is 75,000.5", 225_002)

	updateRow(t, client, "catalog.surcharges", EVENING_SURCHARGE, db.Values{"basis_points": 1250})
	assertTotal(t, client, REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-25 19:00"), "12.5 % of 150,001 is 18,750.125", 168_751)
}

func TestInactiveAndOtherSurchargesDoNotCount(t *testing.T) {
	client := newPriceClient(t)
	eveningChoice := makeChoice(APARTMENT_OPTION, "2026-12-25 19:00")

	updateRow(t, client, "catalog.surcharges", EVENING_SURCHARGE, db.Values{"option_id": HOUSE_OPTION})
	assertTotal(t, client, CLEANING_PRICE_PATH, eveningChoice, "only for another option", 200_000)
	updateRow(t, client, "catalog.surcharges", EVENING_SURCHARGE, db.Values{"option_id": APARTMENT_OPTION})
	assertTotal(t, client, CLEANING_PRICE_PATH, eveningChoice, "only for this option", 220_000)
	updateRow(t, client, "catalog.surcharges", EVENING_SURCHARGE, db.Values{"is_active": false})
	assertTotal(t, client, CLEANING_PRICE_PATH, eveningChoice, "switched off", 200_000)
}

func TestChoicesThatCannotBeBooked(t *testing.T) {
	client := newPriceClient(t)

	refusalCases := map[string]struct {
		pricePath  string
		choiceBody jsonBody
		wantErrors []string
	}{
		"past":                     {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-24 09:00"), []string{"scheduled_at too_early"}},
		"one minute too early":     {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-24 11:59"), []string{"scheduled_at too_early"}},
		"after the last day":       {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2027-01-01 00:00"), []string{"scheduled_at too_late"}},
		"closed on Sunday":         {REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-27 09:00"), []string{"scheduled_at closed_day"}},
		"province without service": {REPAIRS_PRICE_PATH, withField(makeChoice(REPAIR_OPTION, "2026-12-25 09:00"), "province_code", "01"), []string{"province_code not_offered"}},
		"unknown province":         {REPAIRS_PRICE_PATH, withField(makeChoice(REPAIR_OPTION, "2026-12-25 09:00"), "province_code", "00"), []string{"province_code not_offered"}},
		"option of another":        {CLEANING_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-25 09:00"), []string{"option_id not_available"}},
		"hidden option":            {CLEANING_PRICE_PATH, makeChoice(HIDDEN_OPTION, "2026-12-25 09:00"), []string{"option_id not_available"}},
		"unknown option":           {CLEANING_PRICE_PATH, makeChoice(UNKNOWN_ID, "2026-12-25 09:00"), []string{"option_id not_available"}},
		"add-on of another":        {REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, "2026-12-25 09:00", IRONING_ADD_ON, 1), []string{"add_ons.0.add_on_id not_available"}},
		"hidden add-on":            {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 09:00", TOOLS_ADD_ON, 1, HIDDEN_ADD_ON, 1), []string{"add_ons.1.add_on_id not_available"}},
		"add-on twice":             {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 09:00", IRONING_ADD_ON, 1, IRONING_ADD_ON, 1), []string{"add_ons.1.add_on_id duplicate"}},
		"too many":                 {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-25 09:00", IRONING_ADD_ON, 4), []string{"add_ons.0.quantity too_many"}},
		"everything at once": {CLEANING_PRICE_PATH, withField(makeChoice(UNKNOWN_ID, "2026-12-01 09:00", IRONING_ADD_ON, 9), "province_code", "48"),
			[]string{"option_id not_available", "add_ons.0.quantity too_many", "province_code not_offered", "scheduled_at too_early"}},
	}
	for caseName, refusalCase := range refusalCases {
		testResponse := client.PostJSON(refusalCase.pricePath, refusalCase.choiceBody).AssertStatus(http.StatusUnprocessableEntity).AssertJSONPath("code", "validation_failed")
		contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
		if foundErrors := describeErrors(t, testResponse); !slices.Equal(foundErrors, refusalCase.wantErrors) {
			t.Errorf("%s: got %v", caseName, foundErrors)
		}
	}
	// The first and the last possible moment.
	client.PostJSON(CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-24 12:00")).AssertOK()
	client.PostJSON(CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, "2026-12-31 20:00")).AssertOK()
}

func TestRefusalsSpeakTheLanguageOfTheCustomer(t *testing.T) {
	client := newPriceClient(t)
	pastChoice := makeChoice(APARTMENT_OPTION, "2026-12-01 09:00")

	client.WithHeader("Accept-Language", "en").PostJSON(CLEANING_PRICE_PATH, pastChoice).AssertJSONPath("errors.0.message", "Choose a later start time")
	client.WithHeader("Accept-Language", "fr").PostJSON(CLEANING_PRICE_PATH, pastChoice).AssertJSONPath("errors.0.message", "Hãy chọn thời gian bắt đầu muộn hơn")
}

func TestBrokenPriceRequests(t *testing.T) {
	client := newPriceClient(t)
	goodChoice := makeChoice(APARTMENT_OPTION, "2026-12-25 09:00")

	brokenCases := map[string]jsonBody{
		"option_id":            withField(goodChoice, "option_id", nil),
		"option_id ":           withField(goodChoice, "option_id", "abc"),
		"province_code":        withField(goodChoice, "province_code", "VN-SG"),
		"scheduled_at":         withField(goodChoice, "scheduled_at", nil),
		"scheduled_at ":        withField(goodChoice, "scheduled_at", "2026-12-25 09:00"),
		"add_ons.0.quantity":   withField(goodChoice, "add_ons", []jsonBody{{"add_on_id": IRONING_ADD_ON, "quantity": 0}}),
		"add_ons.0.quantity ":  withField(goodChoice, "add_ons", []jsonBody{{"add_on_id": IRONING_ADD_ON, "quantity": -1}}),
		"add_ons.0.quantity  ": withField(goodChoice, "add_ons", []jsonBody{{"add_on_id": IRONING_ADD_ON, "quantity": 1.5}}),
		"add_ons.0.add_on_id":  withField(goodChoice, "add_ons", []jsonBody{{"quantity": 1}}),
		"add_ons":              withField(goodChoice, "add_ons", slices.Repeat([]jsonBody{{"add_on_id": IRONING_ADD_ON, "quantity": 1}}, 51)),
	}
	for fieldName, brokenBody := range brokenCases {
		testResponse := client.PostJSON(CLEANING_PRICE_PATH, brokenBody).AssertStatus(http.StatusBadRequest)
		contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
		if foundErrors := describeErrors(t, testResponse); len(foundErrors) != 1 || foundErrors[0] != strings.TrimSpace(fieldName)+" invalid" {
			t.Errorf("%s: got %v", fieldName, foundErrors)
		}
	}
	for _, serviceId := range []string{"gardening", "nothing", "%00"} {
		client.PostJSON("/v1/services/"+serviceId+"/price", goodChoice).AssertStatus(http.StatusNotFound)
	}
}

func TestPricesFromAppsAreIgnored(t *testing.T) {
	client := newPriceClient(t)
	cheapChoice := makeChoice(APARTMENT_OPTION, "2026-12-25 19:00", IRONING_ADD_ON, 1)
	for _, fieldName := range []string{"price", "total", "surcharge_price"} {
		cheapChoice = withField(cheapChoice, fieldName, 1)
	}
	cheapChoice["add_ons"].([]jsonBody)[0]["price"] = 1

	assertTotal(t, client, CLEANING_PRICE_PATH, cheapChoice, "with prices", 270_000)
}

func newPriceClient(t testing.TB) *laraveltest.Client {
	t.Helper()

	return newExampleClient(t).TravelTo(testNow)
}

// openAllDay lets a test use the minutes around midnight.
func openAllDay(t testing.TB, client *laraveltest.Client) {
	t.Helper()

	updateRow(t, client, "catalog.services", "cleaning", db.Values{"earliest_start_time": "00:00", "latest_end_time": "23:59"})
	for _, optionId := range []string{APARTMENT_OPTION, HOUSE_OPTION} {
		updateRow(t, client, "catalog.service_options", optionId, db.Values{"working_minutes": 1})
	}
}

// makeChoice takes the add-ons as pairs of id and quantity.
func makeChoice(optionId string, startText string, addOnPairs ...any) jsonBody {
	choiceBody := jsonBody{"option_id": optionId, "province_code": "79", "scheduled_at": parseVietnamTime(startText).UTC().Format(time.RFC3339)}
	if len(addOnPairs) > 0 {
		var addOnBodies []jsonBody
		for addOnPair := range slices.Chunk(addOnPairs, 2) {
			addOnBodies = append(addOnBodies, jsonBody{"add_on_id": addOnPair[0], "quantity": addOnPair[1]})
		}
		choiceBody["add_ons"] = addOnBodies
	}

	return choiceBody
}

// withField returns a copy with one field changed, or removed when it is nil.
func withField(originalBody jsonBody, fieldName string, fieldValue any) jsonBody {
	changedBody := maps.Clone(originalBody)
	changedBody[fieldName] = fieldValue
	if fieldValue == nil {
		delete(changedBody, fieldName)
	}

	return changedBody
}

func parseVietnamTime(timeText string) time.Time {
	parsedTime, err := time.Parse("2006-01-02 15:04 -0700", timeText+" +0700")
	if err != nil {
		panic(err)
	}

	return parsedTime
}

func assertTotal(t testing.TB, client *laraveltest.Client, pricePath string, choiceBody jsonBody, caseName string, wantTotal int64) {
	t.Helper()

	if foundPrice := decodePrice(t, client.PostJSON(pricePath, choiceBody).AssertOK()); foundPrice.Total != wantTotal {
		t.Errorf("%s: total %d, want %d (%v)", caseName, foundPrice.Total, wantTotal, describeLines(foundPrice))
	}
}

func decodePrice(t testing.TB, testResponse *webtest.Response) catalog.ServicePrice {
	t.Helper()

	var foundPrice catalog.ServicePrice
	if err := json.Unmarshal([]byte(testResponse.Body), &foundPrice); err != nil {
		t.Fatal(err)
	}
	var lineSum int64
	for _, priceLine := range foundPrice.Lines {
		lineSum += priceLine.Amount
	}
	if lineSum != foundPrice.Total {
		t.Errorf("the lines make %d, the total is %d", lineSum, foundPrice.Total)
	}

	return foundPrice
}

func describeLines(foundPrice catalog.ServicePrice) []string {
	var lineTexts []string
	for _, priceLine := range foundPrice.Lines {
		lineTexts = append(lineTexts, fmt.Sprintf("%s %dx%d", priceLine.Type, priceLine.Quantity, priceLine.UnitPrice))
	}

	return lineTexts
}

func describeErrors(t testing.TB, testResponse *webtest.Response) []string {
	t.Helper()

	var problemBody struct {
		Errors []struct {
			Field string `json:"field"`
			Code  string `json:"code"`
		} `json:"errors"`
	}
	if err := json.Unmarshal([]byte(testResponse.Body), &problemBody); err != nil {
		t.Fatal(err)
	}
	var errorTexts []string
	for _, fieldError := range problemBody.Errors {
		errorTexts = append(errorTexts, fieldError.Field+" "+fieldError.Code)
	}

	return errorTexts
}
