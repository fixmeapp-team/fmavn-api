package catalog_test

import (
	"math"
	"net/http"
	"slices"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"

	"app/tests/contract"
)

const (
	START_REFUSED   = "scheduled_at outside_working_hours"
	THREE_HOURS     = "01938b6e-0001-7000-8000-000000000002"
	NEXT_FRIDAY     = "2026-12-25 "
	WORKING_MESSAGE = "Choose a time so that the work starts at 07:00 or later and ends by 22:00"
)

func TestWorkStaysWithinTheHours(t *testing.T) {
	client := newPriceClient(t)

	hourCases := map[string]struct {
		pricePath  string
		choiceBody jsonBody
		isRefused  bool
	}{
		"one minute before opening":  {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"06:59"), true},
		"at opening":                 {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"07:00"), false},
		"ends at closing":            {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"20:00"), false},
		"ends a minute late":         {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"20:01"), true},
		"add-on ends at closing":     {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"19:00", IRONING_ADD_ON, 1), false},
		"add-on ends late":           {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"20:00", IRONING_ADD_ON, 1), true},
		"quantity counts":            {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"19:00", IRONING_ADD_ON, 2), true},
		"add-on without minutes":     {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"20:00", TOOLS_ADD_ON, 1), false},
		"over midnight":              {CLEANING_PRICE_PATH, makeChoice(HOUSE_OPTION, NEXT_FRIDAY+"21:00"), true},
		"just before midnight":       {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"23:59"), true},
		"midnight":                   {CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"00:00"), true},
		"other option":               {CLEANING_PRICE_PATH, makeChoice(THREE_HOURS, NEXT_FRIDAY+"19:01"), true},
		"unknown length":             {REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, NEXT_FRIDAY+"20:00"), false},
		"unknown length, one minute": {REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, NEXT_FRIDAY+"20:01"), true},
	}
	for caseName, hourCase := range hourCases {
		assertHours(t, client, caseName, hourCase.pricePath, hourCase.choiceBody, hourCase.isRefused)
	}
}

func TestHoursAreVietnameseWhateverTheZone(t *testing.T) {
	client := newPriceClient(t)

	for startText, isRefused := range map[string]bool{"06:59": true, "07:00": false, "20:00": false, "20:01": true} {
		startMoment := parseVietnamTime(NEXT_FRIDAY + startText)
		for _, sentZone := range []*time.Location{time.UTC, time.FixedZone("Vietnam", 7*60*60), time.FixedZone("New York", -5*60*60)} {
			sentText := startMoment.In(sentZone).Format(time.RFC3339)
			assertHours(t, client, sentText, CLEANING_PRICE_PATH, withField(makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"09:00"), "scheduled_at", sentText), isRefused)
		}
	}
}

func TestHoursShowWithOtherProblems(t *testing.T) {
	client := newPriceClient(t)
	tooManyAddOns := withField(makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"21:00"), "add_ons", []jsonBody{{"add_on_id": IRONING_ADD_ON, "quantity": int64(math.MaxInt64)}})

	for caseName, problemCase := range map[string]struct {
		choiceBody jsonBody
		wantErrors []string
	}{
		"wrong province":  {withField(makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"21:00"), "province_code", "48"), []string{"province_code not_offered", START_REFUSED}},
		"wrong option":    {makeChoice(UNKNOWN_ID, NEXT_FRIDAY+"06:00"), []string{"option_id not_available", START_REFUSED}},
		"length unknown":  {makeChoice(UNKNOWN_ID, NEXT_FRIDAY+"21:00"), []string{"option_id not_available"}},
		"endless add-ons": {tooManyAddOns, []string{"add_ons.0.quantity too_many", START_REFUSED}},
		"past":            {makeChoice(APARTMENT_OPTION, "2026-12-01 03:00"), []string{"scheduled_at too_early"}},
	} {
		if foundErrors := describeErrors(t, client.PostJSON(CLEANING_PRICE_PATH, problemCase.choiceBody).AssertStatus(http.StatusUnprocessableEntity)); !slices.Equal(foundErrors, problemCase.wantErrors) {
			t.Errorf("%s: got %v, want %v", caseName, foundErrors, problemCase.wantErrors)
		}
	}
}

func TestHoursCanBeChanged(t *testing.T) {
	client := newPriceClient(t)
	updateRow(t, client, "catalog.services", "cleaning", db.Values{"earliest_start_time": "08:30", "latest_end_time": "18:15"})

	serviceResponse := client.GetJSON(CLEANING_PATH).AssertOK().AssertJSONPath("earliest_start_time", "08:30").AssertJSONPath("latest_end_time", "18:15")
	contract.AssertMatchesSchema(t, "ServiceDetail", serviceResponse.Body)
	for startText, isRefused := range map[string]bool{"08:29": true, "08:30": false, "16:15": false, "16:16": true} {
		assertHours(t, client, startText, CLEANING_PRICE_PATH, makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+startText), isRefused)
	}
	// Other services keep theirs.
	assertHours(t, client, "repairs", REPAIRS_PRICE_PATH, makeChoice(REPAIR_OPTION, NEXT_FRIDAY+"07:00"), false)
}

func TestHoursMessageNamesTheHours(t *testing.T) {
	client := newPriceClient(t)
	nightChoice := makeChoice(APARTMENT_OPTION, NEXT_FRIDAY+"03:00")

	client.WithHeader("Accept-Language", "en").PostJSON(CLEANING_PRICE_PATH, nightChoice).AssertJSONPath("errors.0.message", WORKING_MESSAGE)
	client.WithHeader("Accept-Language", "vi").PostJSON(CLEANING_PRICE_PATH, nightChoice).
		AssertJSONPath("errors.0.message", "Hãy chọn giờ để công việc bắt đầu từ 07:00 và kết thúc muộn nhất lúc 22:00")
}

func assertHours(t testing.TB, client *laraveltest.Client, caseName string, pricePath string, choiceBody jsonBody, isRefused bool) {
	t.Helper()

	priceResponse := client.PostJSON(pricePath, choiceBody)
	if !isRefused {
		if priceResponse.Status != http.StatusOK {
			t.Errorf("%s: %s", caseName, priceResponse.Body)
		}
		return
	}
	contract.AssertMatchesSchema(t, "ProblemDetails", priceResponse.Body)
	if foundErrors := describeErrors(t, priceResponse); priceResponse.Status != http.StatusUnprocessableEntity || !slices.Equal(foundErrors, []string{START_REFUSED}) {
		t.Errorf("%s: %d %v", caseName, priceResponse.Status, foundErrors)
	}
}
