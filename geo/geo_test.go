package geo_test

import (
	"encoding/json"
	"net/http"
	"net/url"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/pagination"
	"go.laravel.com/webtest"

	"app/geo"
	"app/support/requestlimits"
	"app/tests"
	"app/tests/contract"
)

const (
	PROVINCES_PATH    = "/v1/provinces"
	HANOI_WARDS_PATH  = "/v1/provinces/01/wards"
	PROVINCE_COUNT    = 34
	WARD_COUNT        = 3321
	HANOI_WARD_COUNT  = 126
	EVERYTHING_STAYED = "0 added, 0 updated, 3321 unchanged, 0 missing"
)

type unitList struct {
	Items []struct {
		Code         string `json:"code"`
		Name         string `json:"name"`
		FullName     string `json:"full_name"`
		ProvinceCode string `json:"province_code"`
	} `json:"items"`
	NextCursor *string `json:"next_cursor"`
	HasMore    bool    `json:"has_more"`
}

func TestProvincesAreSortedByName(t *testing.T) {
	client := newLoadedClient(t)

	testResponse := client.GetJSON(PROVINCES_PATH + "?limit=100").AssertOK()
	contract.AssertMatchesSchema(t, "ProvinceList", testResponse.Body)
	if cacheControl := testResponse.Header.Get("Cache-Control"); cacheControl != "public, max-age=86400" {
		t.Errorf("Cache-Control is %q", cacheControl)
	}
	provinceList := decodeList(t, testResponse)
	unitNames := listNames(provinceList)
	if len(unitNames) != PROVINCE_COUNT || provinceList.HasMore || provinceList.NextCursor != nil {
		t.Errorf("got %d provinces, has_more %v", len(unitNames), provinceList.HasMore)
	}
	// Đà Nẵng, Đắk Lắk, Điện Biên and Đồng Nai belong with D, not after Z.
	wantOrder := []string{"Cao Bằng", "Đà Nẵng", "Đắk Lắk", "Điện Biên", "Đồng Nai"}
	firstIndex := slices.Index(unitNames, wantOrder[0])
	if firstIndex < 0 || !slices.Equal(unitNames[firstIndex:firstIndex+len(wantOrder)], wantOrder) {
		t.Errorf("wrong order: %v", unitNames)
	}
}

func TestEveryWardIsReadOnce(t *testing.T) {
	client := newLoadedClient(t)

	foundCodes := map[string]bool{}
	nextPath := HANOI_WARDS_PATH + "?limit=50"
	for range 5 {
		testResponse := client.GetJSON(nextPath).AssertOK()
		contract.AssertMatchesSchema(t, "WardList", testResponse.Body)
		wardList := decodeList(t, testResponse)
		for _, foundWard := range wardList.Items {
			if foundCodes[foundWard.Code] || foundWard.ProvinceCode != "01" {
				t.Errorf("unexpected ward %+v", foundWard)
			}
			foundCodes[foundWard.Code] = true
		}
		if !wardList.HasMore {
			break
		}
		nextPath = HANOI_WARDS_PATH + "?limit=50&cursor=" + url.QueryEscape(*wardList.NextCursor)
	}
	if len(foundCodes) != HANOI_WARD_COUNT {
		t.Errorf("read %d wards, want %d", len(foundCodes), HANOI_WARD_COUNT)
	}
}

func TestUnknownProvinceHasNoWards(t *testing.T) {
	client := newLoadedClient(t)

	for _, provinceCode := range []string{"00", "VN-SG", "1", "%00", "%ff"} {
		testResponse := client.GetJSON("/v1/provinces/" + provinceCode + "/wards").AssertStatus(http.StatusNotFound)
		contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
		if testResponse.Header.Get("Cache-Control") == "public, max-age=86400" {
			t.Error("an error is cached for a day")
		}
	}
}

func TestSearchIgnoresAccentsAndCase(t *testing.T) {
	client := newLoadedClient(t)

	searchCases := map[string][]string{
		"ha noi": {"Hà Nội"}, "HÀ NỘI": {"Hà Nội"}, "Ha\u0300 Nô\u0323i": {"Hà Nội"},
		"da nang": {"Đà Nẵng"}, "đà n": {"Đà Nẵng"}, "zzz": {}, "%": {}, "_": {},
	}
	for searchText, wantNames := range searchCases {
		testResponse := client.GetJSON(PROVINCES_PATH + "?q=" + url.QueryEscape(searchText)).AssertOK()
		contract.AssertMatchesSchema(t, "ProvinceList", testResponse.Body)
		if foundNames := listNames(decodeList(t, testResponse)); !slices.Equal(foundNames, wantNames) {
			t.Errorf("q=%s finds %v, want %v", searchText, foundNames, wantNames)
		}
	}
	client.GetJSON(HANOI_WARDS_PATH+"?q=ba+dinh").AssertOK().AssertJSONPath("items.0.full_name", "Phường Ba Đình")
}

func TestWrongListValuesAreRefused(t *testing.T) {
	client := newLoadedClient(t)
	provinceCursor := url.QueryEscape(*decodeList(t, client.GetJSON(PROVINCES_PATH+"?limit=5")).NextCursor)
	searchCursor := url.QueryEscape(*decodeList(t, client.GetJSON(PROVINCES_PATH+"?limit=1&q=a")).NextCursor)

	wrongCases := map[string]string{
		"?limit=0": "bad_request", "?limit=101": "bad_request", "?limit=ten": "bad_request", "?limit=": "bad_request",
		"?q=": "bad_request", "?q=%00": "bad_request", "?q=%ff": "bad_request", "?q=" + strings.Repeat("a", 201): "bad_request",
		"?sort=name": "bad_request", "?filter[name]=a": "bad_request", "?include=wards": "bad_request",
		"?cursor=broken": "invalid_cursor", "?cursor=": "invalid_cursor",
		"?cursor=" + provinceCursor + "x":     "invalid_cursor",
		"?q=ha&cursor=" + provinceCursor:      "invalid_cursor",
		"?cursor=" + searchCursor:             "invalid_cursor",
		"?cursor=" + provinceCursor[:8] + ".": "invalid_cursor",
		// The key of this list with a position by another column.
		"?cursor=" + provinceCursor[:8] + "." + pagination.Cursor{Values: map[string]any{"id": 5}}.String(): "invalid_cursor",
	}
	for queryText, problemCode := range wrongCases {
		testResponse := client.GetJSON(PROVINCES_PATH+queryText).AssertStatus(http.StatusBadRequest).AssertJSONPath("code", problemCode)
		contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
	}
	client.GetJSON(PROVINCES_PATH+"?limit=0").AssertJSONPath("errors.0.field", "limit")
	client.GetJSON(HANOI_WARDS_PATH + "?cursor=" + provinceCursor).AssertStatus(http.StatusBadRequest)
	client.GetJSON(PROVINCES_PATH+"?filter[name]=a").AssertJSONPath("errors.0.field", "filter[name]")
	client.GetJSON(PROVINCES_PATH + "?utm_source=mail").AssertOK()
	// The page size may change between pages.
	client.GetJSON(PROVINCES_PATH + "?limit=7&cursor=" + provinceCursor).AssertOK()
}

func TestReadsAreLimitedPerAddress(t *testing.T) {
	client := newLoadedClient(t)

	var allowedCount int
	for client.GetJSON("/v1/provinces/00/wards").Status == http.StatusNotFound {
		allowedCount++
	}
	// The allowance grows back while the test runs, by ten per second.
	if allowedCount < requestlimits.PUBLIC_READ_LIMIT || allowedCount > 2*requestlimits.PUBLIC_READ_LIMIT {
		t.Errorf("%d requests were allowed", allowedCount)
	}
	// Every public list counts together.
	testResponse := client.GetJSON(PROVINCES_PATH).AssertStatus(http.StatusTooManyRequests)
	contract.AssertMatchesSchema(t, "ProblemDetails", testResponse.Body)
	if testResponse.Header.Get("Retry-After") == "" {
		t.Error("no Retry-After")
	}
	client.WithIP("203.0.113.9").GetJSON(PROVINCES_PATH).AssertOK()
}

func TestLoadingTwiceChangesNothing(t *testing.T) {
	client := newLoadedClient(t)

	client.Command("geo:load").AssertSuccessful().AssertErrorOutputContains(EVERYTHING_STAYED)
	client.AssertDatabaseCount("geo.provinces", PROVINCE_COUNT)
	client.AssertDatabaseCount("geo.wards", WARD_COUNT)
}

func TestLoadingCorrectsAndKeepsUnits(t *testing.T) {
	client := newLoadedClient(t)
	ctx := client.Context()
	if _, err := db.Table("geo.wards").WhereEq("code", "00004").Update(ctx, db.Values{"name": "Old"}); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("geo.wards").Insert(ctx, db.Values{"code": "99999", "province_code": "01", "name": "Gone", "full_name": "Phường Gone", "search_name": "gone"}); err != nil {
		t.Fatal(err)
	}

	client.Command("geo:load").AssertSuccessful().
		AssertErrorOutputContains("0 added, 1 updated, 3320 unchanged, 1 missing").
		AssertErrorOutputContains("kept: 99999")
	client.AssertDatabaseHas("geo.wards", db.Values{"code": "00004", "name": "Ba Đình"})
	client.AssertDatabaseHas("geo.wards", db.Values{"code": "99999"})
}

func TestBrokenFileSavesNothing(t *testing.T) {
	const GOOD_PROVINCES = "code,name,full_name\n01,Hà Nội,Thành phố Hà Nội\n"
	const WARD_COLUMNS = "code,province_code,name,full_name\n"

	fileCases := map[string][3]string{
		"unknown province": {GOOD_PROVINCES, WARD_COLUMNS + "00004,02,Ba Đình,Phường Ba Đình\n", "unknown province"},
		"ward twice":       {GOOD_PROVINCES, WARD_COLUMNS + strings.Repeat("00004,01,Ba Đình,Phường Ba Đình\n", 2), "listed twice"},
		"lost zeros":       {GOOD_PROVINCES, WARD_COLUMNS + "4,01,Ba Đình,Phường Ba Đình\n", "not a valid code"},
		"mixed up names":   {GOOD_PROVINCES, WARD_COLUMNS + "00004,01,Ba Đình,Phường Ngọc Hà\n", "does not end with"},
		"no wards":         {GOOD_PROVINCES, WARD_COLUMNS, "at least one row"},
		"other columns":    {GOOD_PROVINCES, "code,name\n00004,Ba Đình\n", "needs the columns"},
	}
	client := tests.New(t)
	for caseName, fileCase := range fileCases {
		_, err := geo.SaveUnitFiles(client.Context(), fstest.MapFS{
			"data/provinces.csv": {Data: []byte(fileCase[0])},
			"data/wards.csv":     {Data: []byte(fileCase[1])},
		})
		if err == nil || !strings.Contains(err.Error(), fileCase[2]) {
			t.Errorf("%s: got error %v", caseName, err)
		}
	}
	client.AssertDatabaseCount("geo.provinces", 0)
	client.AssertDatabaseCount("geo.wards", 0)
}

func TestOtherModulesCanCheckCodes(t *testing.T) {
	ctx := newLoadedClient(t).Context()

	wardCases := []struct {
		wardCode     string
		provinceCode string
		wantResult   bool
	}{
		{"00004", "01", true}, {"00004", "79", false}, {"99999", "01", false}, {"4", "01", false}, {"", "", false},
	}
	for _, wardCase := range wardCases {
		if isInside, err := geo.IsWardInProvince(ctx, wardCase.wardCode, wardCase.provinceCode); err != nil || isInside != wardCase.wantResult {
			t.Errorf("%+v: got %v, %v", wardCase, isInside, err)
		}
	}
	unknownCodes, err := geo.FindUnknownProvinces(ctx, []string{"01", "00", "79", "VN-SG", "\x00"})
	if err != nil || !slices.Equal(unknownCodes, []string{"00", "VN-SG", "\x00"}) {
		t.Errorf("unknown provinces: %q, %v", unknownCodes, err)
	}
}

func newLoadedClient(t testing.TB) *laraveltest.Client {
	t.Helper()

	client := tests.New(t)
	client.Command("geo:load").AssertSuccessful()

	return client
}

func decodeList(t testing.TB, testResponse *webtest.Response) unitList {
	t.Helper()

	var foundList unitList
	if err := json.Unmarshal([]byte(testResponse.Body), &foundList); err != nil {
		t.Fatal(err)
	}

	return foundList
}

func listNames(foundList unitList) []string {
	unitNames := []string{}
	for _, foundUnit := range foundList.Items {
		unitNames = append(unitNames, foundUnit.Name)
	}

	return unitNames
}
