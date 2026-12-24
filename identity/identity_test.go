package identity_test

import (
	"net/http"
	"strings"
	"testing"
	"uuid"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/routing"
	"go.laravel.com/web"
	"go.laravel.com/webtest"

	"app/identity"
	"app/support/apiproblems"
	"app/tests/contract"
)

const (
	FIRST_PHONE  = "+84901234567"
	SECOND_PHONE = "+84387654321"

	// CALLER_PATH is a protected route that only tests have.
	CALLER_PATH = "/v1/test-caller"
)

type callerBody struct {
	AccountId string                 `json:"account_id"`
	RoleItems []identity.AccountRole `json:"roles"`
}

// withCallerRoute adds a protected route that answers who is calling.
var withCallerRoute = laraveltest.OptionFunc(func(t testing.TB, appOptions *laravel.Options) {
	registerAppRoutes := appOptions.Routes.API
	appOptions.Routes.API = func(apiRouter *routing.Router, appConfig *config.Config) {
		registerAppRoutes(apiRouter, appConfig)
		apiRouter.Get(strings.TrimPrefix(CALLER_PATH, "/v1"), func(webRequest *web.Request) *web.Response {
			currentAccount := identity.GetCurrentAccount(webRequest)

			return web.JSON(callerBody{AccountId: currentAccount.ID.String(), RoleItems: currentAccount.AccountRoles})
		})
	}
})

func createAccount(t testing.TB, client *laraveltest.Client, phoneNumber string, accountRoles ...identity.AccountRole) identity.StoredAccount {
	t.Helper()

	newAccount := identity.StoredAccount{PhoneNumber: &phoneNumber}
	if err := model.Create(client.Context(), &newAccount); err != nil {
		t.Fatal(err)
	}
	for _, accountRole := range accountRoles {
		_, err := db.Exec(client.Context(), "insert into identity.account_roles (account_id, role_name, created_at) values (?, ?, ?)",
			newAccount.ID, accountRole, client.Now())
		if err != nil {
			t.Fatal(err)
		}
	}

	return newAccount
}

func startSession(t testing.TB, client *laraveltest.Client, accountId uuid.UUID) identity.SessionTokens {
	t.Helper()

	sessionTokens, err := identity.StartSession(client.Context(), accountId, "customer")
	if err != nil {
		t.Fatal(err)
	}

	return sessionTokens
}

func executeSql(t testing.TB, client *laraveltest.Client, sqlText string, sqlArguments ...any) {
	t.Helper()

	if _, err := db.Exec(client.Context(), sqlText, sqlArguments...); err != nil {
		t.Fatal(err)
	}
}

func assertProblem(t testing.TB, problemResponse *webtest.Response, httpStatus int, problemCode string) {
	t.Helper()

	problemResponse.
		AssertStatus(httpStatus).
		AssertHeader("Content-Type", apiproblems.PROBLEM_MEDIA_TYPE).
		AssertJSONPath("code", problemCode)
	contract.AssertMatchesSchema(t, "ProblemDetails", problemResponse.Body)
}

func assertUnauthenticated(t testing.TB, problemResponse *webtest.Response) {
	t.Helper()

	assertProblem(t, problemResponse, http.StatusUnauthorized, "unauthenticated")
}
