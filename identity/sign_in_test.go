package identity_test

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"regexp"
	"strings"
	"sync"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"
	"go.laravel.com/smstest"
	"go.laravel.com/webtest"

	"app/bootstrap"
	"app/identity"
	"app/tests"
	"app/tests/contract"
)

const (
	REQUEST_PATH = "/v1/auth/otp"
	VERIFY_PATH  = "/v1/auth/otp/verify"
)

type jsonBody = map[string]any

func TestNewPersonSignsIn(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	sentTexts := smstest.New(client)

	requestResponse := requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
	contract.AssertMatchesSchema(t, "OtpChallenge", requestResponse.Body)

	verifyResponse := verifyCode(client, FIRST_PHONE, "customer", readLastCode(t, sentTexts)).
		AssertStatus(http.StatusOK).
		AssertJSONPath("is_new_account", true)
	contract.AssertMatchesSchema(t, "SignInResult", verifyResponse.Body)

	client.WithToken(readField(t, verifyResponse, "access_token")).GetJSON(CALLER_PATH).
		AssertStatus(http.StatusOK).
		AssertJSONPath("roles", []string{"customer"})
}

func TestKnownPersonKeepsTheAccount(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	sentTexts := smstest.New(client)
	firstCaller := readCaller(t, client, signInWithCode(t, client, sentTexts, FIRST_PHONE, "customer"))

	client.Travel(time.Hour)
	secondResponse := signInWithCode(t, client, sentTexts, FIRST_PHONE, "customer").AssertJSONPath("is_new_account", false)
	if secondCaller := readCaller(t, client, secondResponse); secondCaller.AccountId != firstCaller.AccountId {
		t.Errorf("signed in to %s, then to %s", firstCaller.AccountId, secondCaller.AccountId)
	}

	client.Travel(time.Hour)
	partnerResponse := signInWithCode(t, client, sentTexts, FIRST_PHONE, "partner").AssertJSONPath("is_new_account", false)
	partnerCaller := readCaller(t, client, partnerResponse)
	if partnerCaller.AccountId != firstCaller.AccountId || fmt.Sprint(partnerCaller.RoleItems) != "[customer partner]" {
		t.Errorf("the partner app gave %+v", partnerCaller)
	}
	client.AssertDatabaseCount("identity.accounts", 1)
}

func TestInvalidInputIsBadRequest(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)

	inputCases := map[string]struct {
		requestPath string
		inputBody   jsonBody
		wantField   string
	}{
		"national format":     {REQUEST_PATH, jsonBody{"phone_number": "0901234567", "app": "customer"}, "phone_number"},
		"landline":            {REQUEST_PATH, jsonBody{"phone_number": "+842438123456", "app": "customer"}, "phone_number"},
		"other country":       {REQUEST_PATH, jsonBody{"phone_number": "+15555550123", "app": "customer"}, "phone_number"},
		"second line":         {REQUEST_PATH, jsonBody{"phone_number": FIRST_PHONE + "\n+84901234568", "app": "customer"}, "phone_number"},
		"empty phone":         {REQUEST_PATH, jsonBody{"phone_number": "", "app": "customer"}, "phone_number"},
		"no phone":            {REQUEST_PATH, jsonBody{"app": "customer"}, "phone_number"},
		"phone is a number":   {REQUEST_PATH, jsonBody{"phone_number": 84901234567, "app": "customer"}, "phone_number"},
		"unknown app":         {REQUEST_PATH, jsonBody{"phone_number": FIRST_PHONE, "app": "admin"}, "app"},
		"no app":              {REQUEST_PATH, jsonBody{"phone_number": FIRST_PHONE}, "app"},
		"code with 5 digits":  {VERIFY_PATH, jsonBody{"phone_number": FIRST_PHONE, "app": "customer", "code": "12345"}, "code"},
		"code with letters":   {VERIFY_PATH, jsonBody{"phone_number": FIRST_PHONE, "app": "customer", "code": "12345a"}, "code"},
		"no code":             {VERIFY_PATH, jsonBody{"phone_number": FIRST_PHONE, "app": "customer"}, "code"},
		"unknown app, verify": {VERIFY_PATH, jsonBody{"phone_number": FIRST_PHONE, "app": "admin", "code": "123456"}, "app"},
	}
	for caseName, inputCase := range inputCases {
		t.Run(caseName, func(t *testing.T) {
			badResponse := client.PostJSON(inputCase.requestPath, inputCase.inputBody)
			assertProblem(t, badResponse, http.StatusBadRequest, "bad_request")
			badResponse.AssertJSONPath("errors.0.field", inputCase.wantField)
		})
	}

	for _, requestPath := range []string{REQUEST_PATH, VERIFY_PATH} {
		assertProblem(t, client.PostBody(requestPath, "application/json", []byte("{not json")), http.StatusBadRequest, "bad_request")
	}
	sentTexts.AssertNothingSent()
}

func TestWrongCodeCanBeCorrected(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer")
	sentCode := readLastCode(t, sentTexts)

	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", makeWrongCode(sentCode)), 422, "invalid_otp")
	verifyCode(client, FIRST_PHONE, "customer", sentCode).AssertStatus(http.StatusOK)
}

func TestFifthWrongCodeEndsTheCode(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer")
	sentCode := readLastCode(t, sentTexts)

	for range 4 {
		assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", makeWrongCode(sentCode)), 422, "invalid_otp")
	}
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", makeWrongCode(sentCode)), 422, "otp_attempts_exceeded")
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", sentCode), 422, "otp_attempts_exceeded")
	client.AssertDatabaseEmpty("identity.accounts")

	client.Travel(time.Minute)
	signInWithCode(t, client, sentTexts, FIRST_PHONE, "customer")
}

func TestCodeExpiresAfterThreeMinutes(t *testing.T) {
	for waitTime, wantStatus := range map[time.Duration]int{3*time.Minute - time.Second: 200, 3 * time.Minute: 422} {
		t.Run(waitTime.String(), func(t *testing.T) {
			client := tests.New(t).FreezeSecond()
			sentTexts := smstest.New(client)
			requestCode(client, FIRST_PHONE, "customer")

			client.Travel(waitTime)
			verifyResponse := verifyCode(client, FIRST_PHONE, "customer", readLastCode(t, sentTexts)).AssertStatus(wantStatus)
			if wantStatus != http.StatusOK {
				assertProblem(t, verifyResponse, 422, "otp_expired")
			}
		})
	}
}

func TestCodeWorksOnceAndOnlyWhereItWasRequested(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer")
	sentCode := readLastCode(t, sentTexts)

	assertProblem(t, verifyCode(client, FIRST_PHONE, "partner", sentCode), 422, "invalid_otp")
	assertProblem(t, verifyCode(client, SECOND_PHONE, "customer", sentCode), 422, "invalid_otp")
	verifyCode(client, FIRST_PHONE, "customer", sentCode).AssertStatus(http.StatusOK)
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", sentCode), 422, "invalid_otp")
}

func TestNewerCodeReplacesOlderCode(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer")
	oldCode := readLastCode(t, sentTexts)
	client.Travel(time.Minute)
	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
	newCode := readLastCode(t, sentTexts)
	if oldCode == newCode {
		t.Skip("two random codes were the same")
	}

	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", oldCode), 422, "invalid_otp")
	verifyCode(client, FIRST_PHONE, "customer", newCode).AssertStatus(http.StatusOK)
}

func TestNextCodeNeedsOneMinute(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)

	client.Travel(59 * time.Second)
	assertRateLimited(t, requestCode(client, FIRST_PHONE, "customer"), "1")
	assertRateLimited(t, requestCode(client, FIRST_PHONE, "partner"), "1")
	requestCode(client, SECOND_PHONE, "customer").AssertStatus(http.StatusAccepted)

	client.Travel(time.Second)
	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
}

func TestPhoneNumberGetsFiveCodesPerHour(t *testing.T) {
	client := tests.New(t).FreezeSecond()
	sentTexts := smstest.New(client)
	for range 5 {
		requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
		client.Travel(time.Minute)
	}

	// The first code is 5 minutes old, so its hour ends in 55 minutes.
	assertRateLimited(t, requestCode(client, FIRST_PHONE, "customer"), "3300")
	client.Travel(55*time.Minute - time.Second)
	assertRateLimited(t, requestCode(client, FIRST_PHONE, "customer"), "1")
	client.Travel(time.Second)
	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
	sentTexts.AssertSentTimes(6)
}

func TestAddressAndTotalLimits(t *testing.T) {
	limitCases := map[string]struct {
		variableMap map[string]string
		sendRequest func(client *webtest.Client, callIndex int) *webtest.Response
	}{
		"codes per address": {map[string]string{"OTP_REQUESTS_PER_IP": "3"}, func(client *webtest.Client, callIndex int) *webtest.Response {
			return client.WithIP("203.0.113.7").PostJSON(REQUEST_PATH, jsonBody{"phone_number": makePhone(callIndex), "app": "customer"})
		}},
		"codes per IPv6 network": {map[string]string{"OTP_REQUESTS_PER_IP": "3"}, func(client *webtest.Client, callIndex int) *webtest.Response {
			return client.WithIP(fmt.Sprintf("2001:db8:1:2::%d", callIndex+1)).PostJSON(REQUEST_PATH, jsonBody{"phone_number": makePhone(callIndex), "app": "customer"})
		}},
		"codes in total": {map[string]string{"OTP_REQUESTS_TOTAL": "3"}, func(client *webtest.Client, callIndex int) *webtest.Response {
			return client.WithIP(fmt.Sprintf("203.0.113.%d", callIndex+1)).PostJSON(REQUEST_PATH, jsonBody{"phone_number": makePhone(callIndex), "app": "customer"})
		}},
		"tries per address": {map[string]string{"OTP_VERIFICATIONS_PER_IP": "3"}, func(client *webtest.Client, callIndex int) *webtest.Response {
			return client.WithIP("203.0.113.7").PostJSON(VERIFY_PATH, jsonBody{"phone_number": makePhone(callIndex), "app": "customer", "code": "123456"})
		}},
		"refreshes per address": {map[string]string{"TOKEN_REFRESHES_PER_IP": "3"}, func(client *webtest.Client, callIndex int) *webtest.Response {
			return client.WithIP("203.0.113.7").PostJSON(REFRESH_PATH, jsonBody{"refresh_token": "rt_unknown"})
		}},
	}
	for caseName, limitCase := range limitCases {
		t.Run(caseName, func(t *testing.T) {
			client := tests.New(t, laraveltest.Env(limitCase.variableMap)).FreezeSecond()
			smstest.New(client)
			for callIndex := range 3 {
				if allowedResponse := limitCase.sendRequest(client.Client, callIndex); allowedResponse.Status == http.StatusTooManyRequests {
					t.Fatalf("call %d of 3 was limited", callIndex+1)
				}
			}
			assertRateLimited(t, limitCase.sendRequest(client.Client, 3), "1200")
		})
	}
}

func TestOtherAddressHasItsOwnLimit(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"OTP_REQUESTS_PER_IP": "1"}))
	smstest.New(client)
	for callIndex, callerAddress := range []string{"203.0.113.7", "203.0.113.8", "2001:db8:1:2::1", "2001:db8:1:3::1"} {
		client.WithIP(callerAddress).PostJSON(REQUEST_PATH, jsonBody{"phone_number": makePhone(callIndex), "app": "customer"}).
			AssertStatus(http.StatusAccepted)
	}
}

func TestAnswerNeverTellsWhetherAnAccountExists(t *testing.T) {
	// Without the code in the answer, the bodies must be the same.
	client := tests.New(t, withEnvironment(t, "production")).FreezeSecond()
	sentTexts := smstest.New(client)
	createAccount(t, client, makePhone(1), "customer")
	disabledAccount := createAccount(t, client, makePhone(2), "customer")
	executeSql(t, client, "update identity.accounts set account_status = 'disabled' where id = ?", disabledAccount.ID)

	unknownBody := requestCode(client, makePhone(0), "customer").AssertStatus(http.StatusAccepted).Body
	for _, phoneNumber := range []string{makePhone(1), makePhone(2)} {
		if knownBody := requestCode(client, phoneNumber, "customer").AssertStatus(http.StatusAccepted).Body; knownBody != unknownBody {
			t.Errorf("unknown number: %s\nknown number:   %s", unknownBody, knownBody)
		}
	}
	sentTexts.AssertSentTimes(3)
}

func TestDisabledAccountShowsOnlyForTheRightCode(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)
	createAccount(t, client, FIRST_PHONE, "customer")
	executeSql(t, client, "update identity.accounts set account_status = 'disabled'")
	requestCode(client, FIRST_PHONE, "customer")
	sentCode := readLastCode(t, sentTexts)

	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", makeWrongCode(sentCode)), 422, "invalid_otp")
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", sentCode), 403, "account_disabled")
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", sentCode), 422, "invalid_otp")
	client.AssertDatabaseEmpty("identity.sessions")
}

func TestParallelWrongCodesGetFiveTries(t *testing.T) {
	client := tests.NewWithOwnDatabase(t)
	sentTexts := smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer")
	wrongCode := makeWrongCode(readLastCode(t, sentTexts))

	problemCounts := countProblems(t, 20, func() *webtest.Response {
		return verifyCode(client, FIRST_PHONE, "customer", wrongCode)
	})

	if problemCounts["invalid_otp"] != 4 || problemCounts["otp_attempts_exceeded"] != 16 {
		t.Errorf("got %v", problemCounts)
	}
	client.AssertDatabaseHas("identity.otp_codes", db.Values{"wrong_attempt_count": 5})
}

func TestParallelFirstSignInCreatesOneAccount(t *testing.T) {
	client := tests.NewWithOwnDatabase(t)
	sentTexts := smstest.New(client)
	requestCode(client, FIRST_PHONE, "customer")
	sentCode := readLastCode(t, sentTexts)

	problemCounts := countProblems(t, 5, func() *webtest.Response {
		return verifyCode(client, FIRST_PHONE, "customer", sentCode)
	})

	if problemCounts[""] != 1 || problemCounts["invalid_otp"] != 4 {
		t.Errorf("got %v", problemCounts)
	}
	client.AssertDatabaseCount("identity.accounts", 1).AssertDatabaseCount("identity.sessions", 1)
}

func TestParallelRequestsSendOneCode(t *testing.T) {
	client := tests.NewWithOwnDatabase(t)
	sentTexts := smstest.New(client)

	problemCounts := countProblems(t, 5, func() *webtest.Response { return requestCode(client, FIRST_PHONE, "customer") })

	if problemCounts[""] != 1 || problemCounts["rate_limited"] != 4 {
		t.Errorf("got %v", problemCounts)
	}
	sentTexts.AssertSentTimes(1)
}

func TestSmsFollowsAcceptLanguage(t *testing.T) {
	client := tests.New(t)
	sentTexts := smstest.New(client)

	languageCases := []struct{ languageHeader, wantText string }{
		{"vi", "la ma dang nhap"},
		{"en", "is your sign-in code"},
		{"en-US,en;q=0.9", "is your sign-in code"},
		{"fr;q=0.9, en;q=0.5", "is your sign-in code"},
		{"ja", "la ma dang nhap"},
		{"", "la ma dang nhap"},
		{";;broken", "la ma dang nhap"},
	}
	for caseIndex, languageCase := range languageCases {
		client.WithHeader("Accept-Language", languageCase.languageHeader).
			PostJSON(REQUEST_PATH, jsonBody{"phone_number": makePhone(caseIndex), "app": "customer"}).
			AssertStatus(http.StatusAccepted)
		sentMessage := sentTexts.Sent()[caseIndex]
		if sentMessage.To != makePhone(caseIndex) || !strings.Contains(sentMessage.Text, languageCase.wantText) || len(sentMessage.Text) > 160 {
			t.Errorf("Accept-Language %q sent %q", languageCase.languageHeader, sentMessage.Text)
		}
	}
}

func TestCodeIsNeitherStoredNorLogged(t *testing.T) {
	var logOutput bytes.Buffer
	withCapturedLog := laraveltest.OptionFunc(func(t testing.TB, appOptions *laravel.Options) {
		appOptions.Logger = slog.New(slog.NewTextHandler(&logOutput, &slog.HandlerOptions{Level: slog.LevelInfo}))
	})
	client := tests.New(t, laraveltest.Queue("database"), withCapturedLog)

	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
	otpHash := selectText(t, client, "select code_hash from identity.otp_codes")
	jobPayload := selectText(t, client, "select payload::text from jobs")
	// The log sender writes that it sent something, without the text.
	client.Command("queue:work --stop-when-empty").AssertSuccessful()
	sentCode := findCodeOfHash(t, client, otpHash)

	verifyCode(client, FIRST_PHONE, "customer", sentCode).AssertStatus(http.StatusOK)
	if !strings.Contains(logOutput.String(), FIRST_PHONE) {
		t.Errorf("the log sender did not run:\n%s", logOutput.String())
	}
	if strings.Contains(logOutput.String(), sentCode) || strings.Contains(jobPayload, sentCode) || strings.Contains(jobPayload, FIRST_PHONE) || strings.Contains(otpHash, sentCode) {
		t.Errorf("found the code %s in:\nlog: %s\njob: %s\nhash: %s", sentCode, logOutput.String(), jobPayload, otpHash)
	}
}

func TestReviewerNumberSignsInWithoutSms(t *testing.T) {
	client := tests.New(t, laraveltest.Env(map[string]string{"OTP_TEST_NUMBERS": SECOND_PHONE + ":246802," + FIRST_PHONE + ":135791"}))
	sentTexts := smstest.New(client)

	requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)
	sentTexts.AssertNothingSent()
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", "246802"), 422, "invalid_otp")
	verifyCode(client, FIRST_PHONE, "customer", "135791").AssertStatus(http.StatusOK)

	// The fixed code works like any other: once, after asking for it.
	assertProblem(t, verifyCode(client, FIRST_PHONE, "customer", "135791"), 422, "invalid_otp")
}

func TestStartWithInvalidSettingsFails(t *testing.T) {
	for variableName, variableValue := range map[string]string{
		"OTP_TEST_NUMBERS":         FIRST_PHONE + ":135791,0901234567:246802",
		"OTP_REQUESTS_PER_IP":      "0",
		"OTP_REQUESTS_TOTAL":       "-1",
		"OTP_VERIFICATIONS_PER_IP": "0",
		"TOKEN_REFRESHES_PER_IP":   "0",
	} {
		appOptions := bootstrap.Options()
		appOptions.Env = config.NewEnv(map[string]string{"APP_ENV": "testing", variableName: variableValue})
		_, err := laravel.New(appOptions)
		if err == nil || !strings.Contains(err.Error(), variableName) || strings.Contains(err.Error(), "246802") {
			t.Errorf("%s=%s: got error %v", variableName, variableValue, err)
		}
	}
}

func TestCodeIsReturnedWithoutRealSms(t *testing.T) {
	for _, environmentName := range []string{"local", "testing", "development"} {
		t.Run(environmentName, func(t *testing.T) {
			client := tests.New(t, withEnvironment(t, environmentName))
			sentTexts := smstest.New(client)

			requestResponse := requestCode(client, FIRST_PHONE, "customer").AssertStatus(http.StatusAccepted)

			contract.AssertMatchesSchema(t, "OtpChallenge", requestResponse.Body)
			testCode := readField(t, requestResponse, "test_code")
			if sentCode := readLastCode(t, sentTexts); testCode != sentCode {
				t.Errorf("returned %q, sent %q", testCode, sentCode)
			}
			verifyCode(client, FIRST_PHONE, "customer", testCode).AssertStatus(http.StatusOK)
		})
	}
}

func TestCodeIsNeverReturnedElsewhere(t *testing.T) {
	for _, environmentName := range []string{"staging", "production", "", "Local", "prod", "qa", "local-staging"} {
		t.Run("APP_ENV="+environmentName, func(t *testing.T) {
			client := tests.New(t, withEnvironment(t, environmentName), laraveltest.Env(map[string]string{"OTP_TEST_NUMBERS": SECOND_PHONE + ":246802"}))
			sentTexts := smstest.New(client)

			for _, phoneNumber := range []string{FIRST_PHONE, SECOND_PHONE} {
				requestResponse := requestCode(client, phoneNumber, "customer").AssertStatus(http.StatusAccepted)
				contract.AssertMatchesSchema(t, "OtpChallenge", requestResponse.Body)
				if strings.Contains(requestResponse.Body, "test_code") {
					t.Errorf("the answer has the code: %s", requestResponse.Body)
				}
			}
			verifyCode(client, FIRST_PHONE, "customer", readLastCode(t, sentTexts)).AssertStatus(http.StatusOK)
		})
	}
}

// withEnvironment runs the API as it would run in this environment.
func withEnvironment(t testing.TB, environmentName string) laraveltest.Option {
	t.Helper()

	encodedKey, err := identity.GenerateEncodedKey()
	if err != nil {
		t.Fatal(err)
	}

	return laraveltest.Env(map[string]string{"APP_ENV": environmentName, "APP_URL": "http://example.com", "ACCESS_TOKEN_KEY": encodedKey})
}

func requestCode(client *laraveltest.Client, phoneNumber string, clientApp string) *webtest.Response {
	return client.PostJSON(REQUEST_PATH, jsonBody{"phone_number": phoneNumber, "app": clientApp})
}

func verifyCode(client *laraveltest.Client, phoneNumber string, clientApp string, otpCode string) *webtest.Response {
	return client.PostJSON(VERIFY_PATH, jsonBody{"phone_number": phoneNumber, "app": clientApp, "code": otpCode})
}

func signInWithCode(t testing.TB, client *laraveltest.Client, sentTexts *smstest.Fake, phoneNumber string, clientApp string) *webtest.Response {
	t.Helper()

	requestCode(client, phoneNumber, clientApp).AssertStatus(http.StatusAccepted)

	return verifyCode(client, phoneNumber, clientApp, readLastCode(t, sentTexts)).AssertStatus(http.StatusOK)
}

func readLastCode(t testing.TB, sentTexts *smstest.Fake) string {
	t.Helper()

	sentMessages := sentTexts.Sent()
	if len(sentMessages) == 0 {
		t.Fatal("no SMS was sent")
	}

	return regexp.MustCompile(`\b[0-9]{6}\b`).FindString(sentMessages[len(sentMessages)-1].Text)
}

func readCaller(t testing.TB, client *laraveltest.Client, signInResponse *webtest.Response) callerBody {
	t.Helper()

	callerResponse := client.WithToken(readField(t, signInResponse, "access_token")).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)
	var signedInCaller callerBody
	if err := json.Unmarshal([]byte(callerResponse.Body), &signedInCaller); err != nil {
		t.Fatal(err)
	}

	return signedInCaller
}

func readField(t testing.TB, jsonResponse *webtest.Response, fieldName string) string {
	t.Helper()

	var responseBody jsonBody
	if err := json.Unmarshal([]byte(jsonResponse.Body), &responseBody); err != nil {
		t.Fatal(err)
	}
	fieldText, _ := responseBody[fieldName].(string)

	return fieldText
}

func assertRateLimited(t testing.TB, limitedResponse *webtest.Response, retryAfter string) {
	t.Helper()

	assertProblem(t, limitedResponse, http.StatusTooManyRequests, "rate_limited")
	limitedResponse.AssertHeader("Retry-After", retryAfter)
}

// countProblems sends requests at the same time and counts their problem
// codes; a success counts as "".
func countProblems(t testing.TB, requestCount int, sendRequest func() *webtest.Response) map[string]int {
	t.Helper()

	problemCodes := make([]string, requestCount)
	var waitGroup sync.WaitGroup
	for requestIndex := range requestCount {
		waitGroup.Go(func() { problemCodes[requestIndex] = readField(t, sendRequest(), "code") })
	}
	waitGroup.Wait()

	problemCounts := map[string]int{}
	for _, problemCode := range problemCodes {
		problemCounts[problemCode]++
	}

	return problemCounts
}

func selectText(t testing.TB, client *laraveltest.Client, sqlText string) string {
	t.Helper()

	foundText, err := db.SelectOne[string](client.Context(), sqlText)
	if err != nil {
		t.Fatal(err)
	}

	return foundText
}

// makeWrongCode returns a valid code that is not this one.
func makeWrongCode(rightCode string) string {
	if rightCode == "000000" {
		return "000001"
	}

	return "000000"
}

func makePhone(phoneIndex int) string {
	return fmt.Sprintf("+8490123%04d", phoneIndex)
}

// findCodeOfHash tries every code, which only someone with APP_KEY can do.
func findCodeOfHash(t testing.TB, client *laraveltest.Client, otpHash string) string {
	t.Helper()

	savedCode, err := model.Query[identity.StoredOtpCode]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	for codeNumber := range 1_000_000 {
		otpCode := fmt.Sprintf("%06d", codeNumber)
		if codeHash, err := identity.HashOtpCode(client.Context(), savedCode, otpCode); err == nil && codeHash == otpHash {
			return otpCode
		}
	}
	t.Fatal("no code fits the hash")

	return ""
}
