package identity_test

import (
	"net/http"
	"strings"
	"testing"
	"time"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"

	"app/identity"
	"app/tests"
	"app/tests/contract"
)

const (
	REFRESH_PATH  = "/v1/auth/token/refresh"
	SIGN_OUT_PATH = "/v1/auth/sign-out"
)

func TestRefreshGivesNewTokens(t *testing.T) {
	client := tests.New(t, withCallerRoute).FreezeSecond()
	oldTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE, "customer").ID)

	// The access token is expired by now, which is the usual reason to refresh.
	client.Travel(time.Hour)
	refreshResponse := refreshTokens(client, oldTokens.RefreshToken).AssertStatus(http.StatusOK)
	contract.AssertMatchesSchema(t, "SessionTokens", refreshResponse.Body)

	accessToken, refreshToken := readField(t, refreshResponse, "access_token"), readField(t, refreshResponse, "refresh_token")
	if accessToken == oldTokens.AccessToken || refreshToken == oldTokens.RefreshToken {
		t.Error("a token stayed the same")
	}
	if wantExpiry := client.Now().UTC().Add(30 * 24 * time.Hour).Format(time.RFC3339); readField(t, refreshResponse, "refresh_token_expires_at") != wantExpiry {
		t.Errorf("want the session to last until %s, got %s", wantExpiry, refreshResponse.Body)
	}
	client.WithToken(accessToken).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)
	refreshTokens(client, refreshToken).AssertStatus(http.StatusOK)
	client.AssertDatabaseCount("identity.sessions", 1)
}

func TestReusedTokenEndsTheSession(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	newAccount := createAccount(t, client, FIRST_PHONE, "customer")
	firstTokens := startSession(t, client, newAccount.ID)
	otherTokens := startSession(t, client, newAccount.ID)
	secondResponse := refreshTokens(client, firstTokens.RefreshToken).AssertStatus(http.StatusOK)
	thirdResponse := refreshTokens(client, readField(t, secondResponse, "refresh_token")).AssertStatus(http.StatusOK)

	assertProblem(t, refreshTokens(client, firstTokens.RefreshToken), http.StatusUnauthorized, "refresh_token_reused")

	assertUnauthenticated(t, client.WithToken(readField(t, thirdResponse, "access_token")).GetJSON(CALLER_PATH))
	assertUnauthenticated(t, refreshTokens(client, readField(t, thirdResponse, "refresh_token")))
	assertUnauthenticated(t, refreshTokens(client, firstTokens.RefreshToken))
	refreshTokens(client, otherTokens.RefreshToken).AssertStatus(http.StatusOK)
}

func TestSessionEndsAfterThirtyDays(t *testing.T) {
	for waitTime, wantStatus := range map[time.Duration]int{30*24*time.Hour - time.Second: 200, 30 * 24 * time.Hour: 401} {
		t.Run(waitTime.String(), func(t *testing.T) {
			client := tests.New(t).FreezeSecond()
			sessionTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE, "customer").ID)

			client.Travel(waitTime)
			refreshResponse := refreshTokens(client, sessionTokens.RefreshToken).AssertStatus(wantStatus)
			if wantStatus != http.StatusOK {
				assertUnauthenticated(t, refreshResponse)
			}
		})
	}
}

func TestUnknownOrMissingRefreshToken(t *testing.T) {
	client := tests.New(t)
	sessionTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE, "customer").ID)

	for _, unknownToken := range []string{"rt_unknown", sessionTokens.AccessToken, identity.HashRefreshToken(sessionTokens.RefreshToken), strings.Repeat("a", 5000)} {
		assertUnauthenticated(t, refreshTokens(client, unknownToken))
	}
	for _, requestBody := range []jsonBody{{}, {"refresh_token": ""}, {"refresh_token": nil}, {"refresh_token": 5}} {
		assertProblem(t, client.PostJSON(REFRESH_PATH, requestBody), http.StatusBadRequest, "bad_request")
	}
	refreshTokens(client, sessionTokens.RefreshToken).AssertStatus(http.StatusOK)
}

func TestRefreshChecksTheAccount(t *testing.T) {
	client := tests.New(t)
	disabledTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE, "customer").ID)
	executeSql(t, client, "update identity.accounts set account_status = 'disabled'")
	deletedAccount := createAccount(t, client, SECOND_PHONE, "customer")
	deletedTokens := startSession(t, client, deletedAccount.ID)
	executeSql(t, client, "update identity.accounts set deleted_at = now() where id = ?", deletedAccount.ID)

	assertProblem(t, refreshTokens(client, disabledTokens.RefreshToken), http.StatusForbidden, "account_disabled")
	assertUnauthenticated(t, refreshTokens(client, deletedTokens.RefreshToken))

	// The refusal did not use the token up.
	executeSql(t, client, "update identity.accounts set account_status = 'active'")
	refreshTokens(client, disabledTokens.RefreshToken).AssertStatus(http.StatusOK)
}

func TestParallelRefreshWorksOnce(t *testing.T) {
	client := tests.NewWithOwnDatabase(t)
	sessionTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE, "customer").ID)

	problemCounts := countProblems(t, 5, func() *webtest.Response { return refreshTokens(client, sessionTokens.RefreshToken) })

	if problemCounts[""] != 1 || problemCounts["refresh_token_reused"] != 1 || problemCounts["unauthenticated"] != 3 {
		t.Errorf("got %v", problemCounts)
	}
}

func TestSignOutEndsOnlyThisSession(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	newAccount := createAccount(t, client, FIRST_PHONE, "customer")
	firstDevice, secondDevice := startSession(t, client, newAccount.ID), startSession(t, client, newAccount.ID)

	client.WithToken(firstDevice.AccessToken).PostJSON(SIGN_OUT_PATH, nil).AssertStatus(http.StatusNoContent)

	assertUnauthenticated(t, client.WithToken(firstDevice.AccessToken).GetJSON(CALLER_PATH))
	assertUnauthenticated(t, refreshTokens(client, firstDevice.RefreshToken))
	assertUnauthenticated(t, client.WithToken(firstDevice.AccessToken).PostJSON(SIGN_OUT_PATH, nil))
	assertUnauthenticated(t, client.PostJSON(SIGN_OUT_PATH, nil))
	client.WithToken(secondDevice.AccessToken).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)
	refreshTokens(client, secondDevice.RefreshToken).AssertStatus(http.StatusOK)
}

func TestOldSessionsAreRemoved(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	newAccount := createAccount(t, client, FIRST_PHONE, "customer")
	monthAgo := client.Now().Add(-30 * 24 * time.Hour)
	sessionTimes := map[string][2]any{
		"active":          {client.Now().Add(time.Hour), nil},
		"expired 30 days": {monthAgo, nil},
		"expired longer":  {monthAgo.Add(-time.Second), nil},
		"revoked 30 days": {client.Now(), monthAgo},
		"revoked longer":  {client.Now(), monthAgo.Add(-time.Second)},
	}
	for sessionName, endTimes := range sessionTimes {
		sessionTokens := startSession(t, client, newAccount.ID)
		// A used token on each session: it must not stop the removal.
		refreshTokens(client, sessionTokens.RefreshToken).AssertStatus(http.StatusOK)
		executeSql(t, client, "update identity.sessions set refresh_token_hash = ?, expires_at = ?, revoked_at = ? where id = (select id from identity.sessions order by id desc limit 1)",
			identity.HashRefreshToken(sessionName), endTimes[0], endTimes[1])
	}

	for range 2 {
		if err := identity.RemoveEndedSessions(client.Context()); err != nil {
			t.Fatal(err)
		}
	}

	for sessionName := range sessionTimes {
		sessionRow := map[string]any{"refresh_token_hash": identity.HashRefreshToken(sessionName)}
		if strings.HasSuffix(sessionName, "longer") {
			client.AssertDatabaseMissing("identity.sessions", sessionRow)
		} else {
			client.AssertDatabaseHas("identity.sessions", sessionRow)
		}
	}
	client.AssertDatabaseCount("identity.used_refresh_tokens", 3)
}

func TestOldCodesAreRemoved(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
	client.Travel(24 * time.Hour)
	requestCode(client, SECOND_PHONE, "customer").AssertStatus(http.StatusAccepted)

	for _, wantCount := range []int{2, 1} {
		if err := identity.RemoveOldOtpCodes(client.Context()); err != nil {
			t.Fatal(err)
		}
		client.AssertDatabaseCount("identity.otp_codes", wantCount)
		client.Travel(time.Second)
	}
}

func TestCleanUpsAreScheduled(t *testing.T) {
	scheduleList := tests.New(t).Command("schedule:list").AssertSuccessful().Stdout
	for _, taskName := range []string{"identity.remove-ended-sessions", "identity.remove-old-otp-codes", "identity.remove-personal-data"} {
		if !strings.Contains(scheduleList, taskName) {
			t.Errorf("%s is not in:\n%s", taskName, scheduleList)
		}
	}
}

func refreshTokens(client *laraveltest.Client, refreshToken string) *webtest.Response {
	return client.PostJSON(REFRESH_PATH, jsonBody{"refresh_token": refreshToken})
}
