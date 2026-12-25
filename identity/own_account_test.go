package identity_test

import (
	"bytes"
	"encoding/json"
	"log/slog"
	"maps"
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/db"
	"go.laravel.com/eventtest"
	"go.laravel.com/laraveltest"
	"go.laravel.com/smstest"
	"go.laravel.com/webtest"

	"app/identity"
	"app/tests"
	"app/tests/contract"
)

const ME_PATH = "/v1/me"

func TestReadOwnAccount(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)

	accountResponse := client.GetJSON(ME_PATH).AssertStatus(http.StatusOK)

	contract.AssertMatchesSchema(t, "Account", accountResponse.Body)
	accountResponse.
		AssertJSONPath("phone_number", FIRST_PHONE).
		AssertJSONPath("roles", []string{"customer"}).
		AssertJSONPath("language", "vi").
		AssertJSONPath("display_name", nil)
}

func TestOwnAccountNeedsAnActiveAccount(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)
	sendAll := func(caller *laraveltest.Client) []*webtest.Response {
		return []*webtest.Response{caller.GetJSON(ME_PATH), caller.PatchJSON(ME_PATH, jsonBody{"display_name": "An"}), caller.DeleteJSON(ME_PATH, nil)}
	}

	for _, anonymousResponse := range sendAll(client.WithToken("")) {
		assertUnauthenticated(t, anonymousResponse)
	}
	executeSql(t, client, "update identity.accounts set account_status = 'disabled'")
	for _, disabledResponse := range sendAll(client) {
		assertProblem(t, disabledResponse, http.StatusForbidden, "account_disabled")
	}
	client.AssertDatabaseHas("identity.accounts", db.Values{"display_name": nil, "deleted_at": nil})
}

func TestChangeOnlyTheFieldsThatAreSent(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)
	wantAccount := readAccount(t, client.GetJSON(ME_PATH))

	for _, changeStep := range []jsonBody{
		{"display_name": "Nguyễn Văn An", "email": "an.nguyen@example.com", "language": "en", "gender": "female", "birth_on": "1990-04-30"},
		{"display_name": "Trần Thị Bình"},
		{"email": nil},
		{"gender": nil, "birth_on": nil},
		{"display_name": nil, "language": "vi"},
	} {
		changeResponse := client.PatchJSON(ME_PATH, changeStep).AssertStatus(http.StatusOK)
		contract.AssertMatchesSchema(t, "Account", changeResponse.Body)
		maps.Copy(wantAccount, changeStep)
		for responseName, gotAccount := range map[string]jsonBody{"PATCH": readAccount(t, changeResponse), "GET": readAccount(t, client.GetJSON(ME_PATH))} {
			if wantJson, gotJson := encodeJson(t, wantAccount), encodeJson(t, gotAccount); wantJson != gotJson {
				t.Errorf("%s after %v\nwant %s\ngot  %s", responseName, changeStep, wantJson, gotJson)
			}
		}
	}
}

func TestInvalidChangesAreRefused(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)
	// 23:30 in UTC is already the next day in Vietnam.
	client.TravelTo(time.Date(2027, 3, 1, 23, 30, 0, 0, time.UTC))
	_, accessToken := signInAgain(t, client)
	client = client.WithToken(accessToken)
	accountBefore := client.GetJSON(ME_PATH).AssertStatus(http.StatusOK).Body

	for fieldName, invalidValues := range map[string][]any{
		"display_name": {"", "   ", strings.Repeat("ễ", 101), "An\u0000", "An\nBình", 5},
		"email":        {"", "an.nguyen", "an@", strings.Repeat("a", 243) + "@example.com", 5},
		"language":     {"", nil, "fr", "EN", 5},
		"gender":       {"", "unknown", 5},
		"birth_on":     {"", "2027-03-02", "2027-03-03", "2027-02-30", "30/04/1990", 1990},
	} {
		for _, invalidValue := range invalidValues {
			refusedResponse := client.PatchJSON(ME_PATH, jsonBody{fieldName: invalidValue})
			assertProblem(t, refusedResponse, http.StatusUnprocessableEntity, "validation_failed")
			refusedResponse.AssertJSONPath("errors.0.field", fieldName)
		}
	}
	for _, emptyChange := range []jsonBody{{}, {"phone_number": SECOND_PHONE, "roles": []string{"partner"}, "id": "1", "avatar_url": "https://example.com/a.png"}} {
		assertProblem(t, client.PatchJSON(ME_PATH, emptyChange), http.StatusUnprocessableEntity, "validation_failed")
	}
	assertProblem(t, client.PatchBody(ME_PATH, "application/json", []byte("{not json")), http.StatusBadRequest, "bad_request")

	if accountAfter := client.GetJSON(ME_PATH).Body; accountAfter != accountBefore {
		t.Errorf("the account changed:\n%s\n%s", accountBefore, accountAfter)
	}
}

func TestLimitsOfValidChanges(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)
	client.TravelTo(time.Date(2027, 3, 1, 23, 30, 0, 0, time.UTC))
	_, accessToken := signInAgain(t, client)
	client = client.WithToken(accessToken)

	for _, validChange := range []jsonBody{
		{"display_name": "Ễ"},
		{"display_name": strings.Repeat("ễ", 100)},
		{"birth_on": "2027-03-01"},
		{"gender": "other"},
	} {
		changeResponse := client.PatchJSON(ME_PATH, validChange).AssertStatus(http.StatusOK)
		for fieldName, wantValue := range validChange {
			changeResponse.AssertJSONPath(fieldName, wantValue)
		}
	}
}

func TestUnchangeableFieldsAreIgnored(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)
	wantAccount := readAccount(t, client.GetJSON(ME_PATH))
	wantAccount["display_name"] = "An"

	changeResponse := client.PatchJSON(ME_PATH, jsonBody{"display_name": "An", "phone_number": SECOND_PHONE, "roles": []string{"partner"}, "id": "1"}).AssertStatus(http.StatusOK)

	if wantJson, gotJson := encodeJson(t, wantAccount), encodeJson(t, readAccount(t, changeResponse)); wantJson != gotJson {
		t.Errorf("want %s\ngot  %s", wantJson, gotJson)
	}
}

func TestOtherAccountsStayTheSame(t *testing.T) {
	client, _ := signInClient(t, FIRST_PHONE)
	otherAccount := createAccount(t, client, SECOND_PHONE, "customer")
	otherTokens := startSession(t, client, otherAccount.ID)
	otherBefore := client.WithToken(otherTokens.AccessToken).GetJSON(ME_PATH).AssertStatus(http.StatusOK).Body

	client.PatchJSON(ME_PATH, jsonBody{"display_name": "An"}).AssertStatus(http.StatusOK)
	client.DeleteJSON(ME_PATH, nil).AssertStatus(http.StatusNoContent)

	if otherAfter := client.WithToken(otherTokens.AccessToken).GetJSON(ME_PATH).AssertStatus(http.StatusOK).Body; otherAfter != otherBefore {
		t.Errorf("the other account changed:\n%s\n%s", otherBefore, otherAfter)
	}
}

func TestDeleteSignsOutEverywhere(t *testing.T) {
	client, ownAccount := signInClient(t, FIRST_PHONE)
	secondDevice := startSession(t, client, ownAccount.ID)
	dispatchedEvents := eventtest.New(client)

	client.DeleteJSON(ME_PATH, nil).AssertStatus(http.StatusNoContent)

	assertUnauthenticated(t, client.GetJSON(ME_PATH))
	assertUnauthenticated(t, client.DeleteJSON(ME_PATH, nil))
	assertUnauthenticated(t, client.WithToken(secondDevice.AccessToken).GetJSON(ME_PATH))
	assertUnauthenticated(t, refreshTokens(client, secondDevice.RefreshToken))
	client.AssertDatabaseMissing("identity.sessions", db.Values{"revoked_at": nil})
	dispatchedEvents.AssertDispatched(func(deletedEvent identity.AccountDeleted) bool { return deletedEvent.AccountId == ownAccount.ID })
}

func TestSignInAfterDeletionCreatesNewAccount(t *testing.T) {
	client, ownAccount := signInClient(t, FIRST_PHONE)
	client.PatchJSON(ME_PATH, jsonBody{"display_name": "An", "email": "an@example.com"}).AssertStatus(http.StatusOK)
	client.DeleteJSON(ME_PATH, nil).AssertStatus(http.StatusNoContent)

	signInResponse, accessToken := signInAgain(t, client)

	signInResponse.AssertJSONPath("is_new_account", true)
	newAccount := readAccount(t, client.WithToken(accessToken).GetJSON(ME_PATH))
	if newAccount["id"] == ownAccount.ID.String() || newAccount["display_name"] != nil || newAccount["email"] != nil {
		t.Errorf("got %v", newAccount)
	}
}

func TestPersonalDataIsRemovedAfterSevenDays(t *testing.T) {
	client, ownAccount := signInClient(t, FIRST_PHONE)
	client.FreezeSecond()
	client.PatchJSON(ME_PATH, jsonBody{"display_name": "An", "email": "an@example.com", "language": "en", "gender": "male", "birth_on": "1990-04-30"}).AssertStatus(http.StatusOK)
	activeAccount := createAccount(t, client, SECOND_PHONE, "customer")
	client.DeleteJSON(ME_PATH, nil).AssertStatus(http.StatusNoContent)

	client.Travel(7*24*time.Hour - time.Second)
	removePersonalData(t, client)
	client.AssertDatabaseHas("identity.accounts", db.Values{"id": ownAccount.ID, "display_name": "An", "phone_number": FIRST_PHONE})

	client.Travel(time.Second)
	removePersonalData(t, client)
	cleanedRow := db.Values{"id": ownAccount.ID, "phone_number": nil, "display_name": nil, "email": nil, "language": "vi", "gender": nil, "birth_on": nil}
	client.AssertDatabaseHas("identity.accounts", cleanedRow)
	cleanedAt := selectText(t, client, "select personal_data_removed_at::text from identity.accounts where personal_data_removed_at is not null")

	client.Travel(24 * time.Hour)
	removePersonalData(t, client)
	if repeatedAt := selectText(t, client, "select personal_data_removed_at::text from identity.accounts where personal_data_removed_at is not null"); repeatedAt != cleanedAt {
		t.Errorf("cleaned at %s and again at %s", cleanedAt, repeatedAt)
	}
	client.AssertDatabaseHas("identity.accounts", db.Values{"id": activeAccount.ID, "phone_number": SECOND_PHONE})
}

func TestOneFailureDoesNotStopTheCleanUp(t *testing.T) {
	client := tests.New(t)
	var failingId, otherId = createAccount(t, client, FIRST_PHONE).ID, createAccount(t, client, SECOND_PHONE).ID
	executeSql(t, client, "update identity.accounts set display_name = 'Secret Name', deleted_at = ?", client.Now().Add(-31*24*time.Hour))
	executeSql(t, client, "alter table identity.accounts add constraint keep_failing_account check (id <> '"+failingId.String()+"' or phone_number is not null)")

	var logOutput bytes.Buffer
	defaultLogger := slog.Default()
	slog.SetDefault(slog.New(slog.NewTextHandler(&logOutput, nil)))
	t.Cleanup(func() { slog.SetDefault(defaultLogger) })
	if err := identity.RemovePersonalData(client.Context()); err == nil || !strings.Contains(err.Error(), "1 of 2") {
		t.Errorf("got error %v", err)
	}
	client.AssertDatabaseHas("identity.accounts", db.Values{"id": failingId, "phone_number": FIRST_PHONE})
	client.AssertDatabaseHas("identity.accounts", db.Values{"id": otherId, "phone_number": nil})
	for _, wantedText := range []string{"removed_count=1 failed_count=1", "kept longer than 30 days", "account_count=1"} {
		if !strings.Contains(logOutput.String(), wantedText) {
			t.Errorf("%q is not in the log:\n%s", wantedText, logOutput.String())
		}
	}
	if strings.Contains(logOutput.String(), "Secret Name") || strings.Contains(logOutput.String(), FIRST_PHONE) {
		t.Errorf("personal data in the log:\n%s", logOutput.String())
	}

	executeSql(t, client, "alter table identity.accounts drop constraint keep_failing_account")
	logOutput.Reset()
	removePersonalData(t, client)
	client.AssertDatabaseMissing("identity.accounts", db.Values{"personal_data_removed_at": nil})
	if strings.Contains(logOutput.String(), "30 days") {
		t.Errorf("a warning without a reason:\n%s", logOutput.String())
	}
}

func signInClient(t testing.TB, phoneNumber string) (*laraveltest.Client, identity.StoredAccount) {
	t.Helper()

	client := tests.New(t)
	ownAccount := createAccount(t, client, phoneNumber, "customer")

	return client.WithToken(startSession(t, client, ownAccount.ID).AccessToken), ownAccount
}

// signInAgain signs in with an SMS code and returns the new access token.
func signInAgain(t testing.TB, client *laraveltest.Client) (*webtest.Response, string) {
	t.Helper()

	signInResponse := signInWithCode(t, client, smstest.New(client), FIRST_PHONE, "customer")

	return signInResponse, readField(t, signInResponse, "access_token")
}

func removePersonalData(t testing.TB, client *laraveltest.Client) {
	t.Helper()

	if err := identity.RemovePersonalData(client.Context()); err != nil {
		t.Fatal(err)
	}
}

func readAccount(t testing.TB, accountResponse *webtest.Response) jsonBody {
	t.Helper()

	var accountFields jsonBody
	if err := json.Unmarshal([]byte(accountResponse.AssertStatus(http.StatusOK).Body), &accountFields); err != nil {
		t.Fatal(err)
	}

	return accountFields
}

func encodeJson(t testing.TB, jsonValue any) string {
	t.Helper()

	encodedValue, err := json.Marshal(jsonValue)
	if err != nil {
		t.Fatal(err)
	}

	return string(encodedValue)
}
