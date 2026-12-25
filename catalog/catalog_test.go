package catalog_test

import (
	"context"
	"crypto/ecdsa"
	"crypto/elliptic"
	"crypto/rand"
	"crypto/x509"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/tests"
	"app/tests/contract"
)

const (
	SERVICES_PATH = "/v1/services"
	CLEANING_PATH = "/v1/services/cleaning"
)

type serviceAnswer struct {
	ID            string            `json:"id"`
	Name          map[string]string `json:"name"`
	PropertyTypes []struct {
		ID string `json:"id"`
	} `json:"property_types"`
	Options []struct {
		Name map[string]string `json:"name"`
	} `json:"options"`
	AddOns []struct {
		Name map[string]string `json:"name"`
	} `json:"add_ons"`
	Badges []struct {
		Name map[string]string `json:"name"`
	} `json:"badges"`
}

func TestServicesAreListedByProvince(t *testing.T) {
	client := newExampleClient(t)

	filterCases := map[string][]string{
		"":                                 {"cleaning", "repairs"},
		"?filter[province_code]=79":        {"cleaning", "repairs"},
		"?filter[province_code]=01":        {"cleaning"},
		"?filter[province_code]=01,79":     {"cleaning", "repairs"},
		"?filter[province_code]=48":        {},
		"?filter%5Bprovince_code%5D=01,48": {"cleaning"},
	}
	for queryText, wantServices := range filterCases {
		testResponse := client.GetJSON(SERVICES_PATH + queryText).AssertOK()
		contract.AssertMatchesSchema(t, "ServiceList", testResponse.Body)
		if foundServices := listServiceIds(t, testResponse); !slices.Equal(foundServices, wantServices) {
			t.Errorf("%s: got %v, want %v", queryText, foundServices, wantServices)
		}
	}
}

func TestWrongFiltersAreRefused(t *testing.T) {
	client := newExampleClient(t)

	for _, queryText := range []string{
		"?filter[province_code]=00", "?filter[province_code]=VN-SG", "?filter[province_code]=79,00", "?filter[province_code]=",
		"?filter[province_code]=%00", "?filter[province]=79", "?q=clean", "?limit=0",
	} {
		testResponse := client.GetJSON(SERVICES_PATH + queryText).AssertStatus(http.StatusBadRequest)
		contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
	}
	client.GetJSON(SERVICES_PATH+"?filter[province_code]=00").AssertJSONPath("errors.0.field", "filter[province_code]")
}

func TestServicesKeepTheOrderOfStaff(t *testing.T) {
	client := newExampleClient(t)
	updateRow(t, client, "catalog.services", "repairs", db.Values{"sort_order": 1})
	updateRow(t, client, "catalog.services", "cleaning", db.Values{"sort_order": 2})

	firstPage := client.GetJSON(SERVICES_PATH + "?limit=1").AssertOK()
	var listBody struct {
		NextCursor string `json:"next_cursor"`
	}
	if err := json.Unmarshal([]byte(firstPage.Body), &listBody); err != nil {
		t.Fatal(err)
	}
	secondPage := client.GetJSON(SERVICES_PATH + "?limit=1&cursor=" + url.QueryEscape(listBody.NextCursor)).AssertOK()
	if foundServices := append(listServiceIds(t, firstPage), listServiceIds(t, secondPage)...); !slices.Equal(foundServices, []string{"repairs", "cleaning"}) {
		t.Errorf("got %v", foundServices)
	}
}

func TestServiceDetail(t *testing.T) {
	client := newExampleClient(t)

	testResponse := client.GetJSON(CLEANING_PATH).AssertOK().
		AssertJSONPath("description.en", "Cleaning by the hour").
		AssertJSONPath("week_days.6", "sunday").
		AssertJSONPath("minimum_notice_minutes", 120).
		AssertJSONPath("maximum_days_ahead", 7).
		AssertJSONPath("earliest_start_time", "07:00").
		AssertJSONPath("latest_end_time", "22:00").
		AssertJSONPath("options.0.price", 200000).
		AssertJSONPath("options.0.currency", "VND").
		AssertJSONPath("add_ons.0.maximum_quantity", 3)
	contract.AssertMatchesSchema(t, "ServiceDetail", testResponse.Body)

	foundService := decodeService(t, testResponse)
	if len(foundService.PropertyTypes) != 2 || foundService.PropertyTypes[0].ID != "apartment" || len(foundService.Badges) != 1 {
		t.Errorf("wrong property types or badges: %+v", foundService)
	}
	// The hidden option and add-on are missing.
	if len(foundService.Options) != 3 || len(foundService.AddOns) != 2 || strings.Contains(testResponse.Body, "Cooking") {
		t.Errorf("wrong options or add-ons: %+v", foundService)
	}
}

func TestOnlyUsedPropertyTypesAreShown(t *testing.T) {
	client := newExampleClient(t)
	if _, err := db.Table("catalog.service_options").WhereEq("property_type_id", "house").Update(client.Context(), db.Values{"is_visible": false}); err != nil {
		t.Fatal(err)
	}

	foundService := decodeService(t, client.GetJSON(CLEANING_PATH).AssertOK())
	if len(foundService.PropertyTypes) != 1 || foundService.PropertyTypes[0].ID != "apartment" {
		t.Errorf("got %+v", foundService.PropertyTypes)
	}
	client.AssertDatabaseHas("catalog.service_options", db.Values{"property_type_id": "house", "price": 400000})
}

func TestHiddenAndUnknownServices(t *testing.T) {
	client := newExampleClient(t)

	for _, serviceId := range []string{"gardening", "nothing", "Cleaning", "%00", "1"} {
		testResponse := client.GetJSON(SERVICES_PATH + "/" + serviceId).AssertStatus(http.StatusNotFound)
		contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
	}
}

func TestMissingLanguagesAreLeftOut(t *testing.T) {
	client := newExampleClient(t)
	updateRow(t, client, "catalog.services", "cleaning", db.Values{"name": `{"vi": "Dọn dẹp nhà", "en": ""}`})

	for _, serviceId := range []string{"cleaning", "repairs"} {
		foundService := decodeService(t, client.GetJSON(SERVICES_PATH+"/"+serviceId).AssertOK())
		if _, hasEnglish := foundService.Name["en"]; hasEnglish || foundService.Name["vi"] == "" {
			t.Errorf("%s: %v", serviceId, foundService.Name)
		}
	}
}

func TestDatabaseRefusesBrokenRows(t *testing.T) {
	client := newExampleClient(t)

	brokenCases := []struct {
		tableName string
		newValues db.Values
	}{
		{"catalog.services", db.Values{"name": `{"en": "Cleaning"}`}},
		{"catalog.services", db.Values{"name": `{"vi": " "}`}},
		{"catalog.services", db.Values{"description": `{"en": "Cleaning"}`}},
		{"catalog.services", db.Values{"week_days": "{}"}},
		{"catalog.services", db.Values{"week_days": "{0}"}},
		{"catalog.services", db.Values{"icon_url": "http://example.com/icon.png"}},
		{"catalog.services", db.Values{"minimum_notice_minutes": -1}},
		{"catalog.services", db.Values{"earliest_start_time": "22:00", "latest_end_time": "06:00"}},
		{"catalog.services", db.Values{"latest_end_time": "24:00"}},
		{"catalog.services", db.Values{"latest_end_time": nil}},
		{"catalog.service_options", db.Values{"price": -1}},
		{"catalog.service_options", db.Values{"working_minutes": 0}},
		{"catalog.service_options", db.Values{"service_id": "nothing"}},
		{"catalog.add_ons", db.Values{"price": -1}},
		{"catalog.add_ons", db.Values{"maximum_quantity": 0}},
		{"catalog.surcharges", db.Values{"fixed_amount": -1}},
		{"catalog.surcharges", db.Values{"fixed_amount": 0, "basis_points": 0}},
		{"catalog.surcharges", db.Values{"from_time": "22:00", "until_time": "06:00"}},
		{"catalog.surcharges", db.Values{"from_time": "22:00", "until_time": nil}},
		{"catalog.surcharges", db.Values{"starts_on": "2026-12-25", "ends_on": "2026-12-24"}},
		{"catalog.surcharges", db.Values{"week_days": "{8}"}},
		// An option of another service.
		{"catalog.surcharges", db.Values{"option_id": "01938b6e-0001-7000-8000-000000000005"}},
	}
	for _, brokenCase := range brokenCases {
		err := db.Transaction(client.Context(), func(ctx context.Context) error {
			_, err := db.Table(brokenCase.tableName).Update(ctx, brokenCase.newValues)

			return err
		})
		if err == nil || !strings.Contains(err.Error(), "violates") {
			t.Errorf("%s does not refuse %v: %v", brokenCase.tableName, brokenCase.newValues, err)
		}
	}
}

func TestExamplesCanBeLoadedAgain(t *testing.T) {
	client := newExampleClient(t)

	client.Command("catalog:load-examples").AssertSuccessful()
	client.AssertDatabaseCount("catalog.services", 3)
}

func TestExamplesNeedProvinces(t *testing.T) {
	tests.New(t).Command("catalog:load-examples").AssertFailed().AssertErrorOutputContains("geo:load")
}

func TestExamplesStayAwayFromCustomers(t *testing.T) {
	for _, environmentName := range []string{"staging", "production"} {
		t.Run(environmentName, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(map[string]string{"APP_ENV": environmentName, "ACCESS_TOKEN_KEY": makeAccessTokenKey(t)}))
			client.Command("geo:load").AssertSuccessful()
			client.Command("catalog:load-examples").AssertFailed().AssertErrorOutputContains("does not run with APP_ENV=" + environmentName)
			client.AssertDatabaseCount("catalog.services", 0)
		})
	}
}

func newExampleClient(t testing.TB) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	client.Command("geo:load").AssertSuccessful()
	client.Command("catalog:load-examples").AssertSuccessful()

	return client
}

func updateRow(t testing.TB, client *laraveltest.Client, tableName string, rowId string, newValues db.Values) {
	t.Helper()

	if changedCount, err := db.Table(tableName).WhereEq("id", rowId).Update(client.Context(), newValues); err != nil || changedCount != 1 {
		t.Fatalf("%s %s: %d rows changed, %v", tableName, rowId, changedCount, err)
	}
}

func decodeService(t testing.TB, testResponse *webtest.Response) serviceAnswer {
	t.Helper()

	var foundService serviceAnswer
	if err := json.Unmarshal([]byte(testResponse.Body), &foundService); err != nil {
		t.Fatal(err)
	}

	return foundService
}

func listServiceIds(t testing.TB, testResponse *webtest.Response) []string {
	t.Helper()

	var listBody struct {
		Items []serviceAnswer `json:"items"`
	}
	if err := json.Unmarshal([]byte(testResponse.Body), &listBody); err != nil {
		t.Fatal(err)
	}
	serviceIds := []string{}
	for _, listedService := range listBody.Items {
		serviceIds = append(serviceIds, listedService.ID)
	}

	return serviceIds
}

func makeAccessTokenKey(t testing.TB) string {
	t.Helper()

	privateKey, err := ecdsa.GenerateKey(elliptic.P256(), rand.Reader)
	if err != nil {
		t.Fatal(err)
	}
	keyBytes, err := x509.MarshalPKCS8PrivateKey(privateKey)
	if err != nil {
		t.Fatal(err)
	}

	return base64.StdEncoding.EncodeToString(keyBytes)
}
