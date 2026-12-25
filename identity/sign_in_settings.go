package identity

import (
	"fmt"
	"regexp"
	"slices"
	"strings"

	"go.laravel.com/config"
)

// signInSettings are the parts of sign-in that an environment can change.
type signInSettings struct {
	// Whether the answer to a code request holds the code itself.
	isCodeReturned bool
	// Requests for a code, per IP address and hour.
	addressRequestLimit int
	// Requests for a code from everyone together, per hour: the most that a
	// flood of requests can cost us in SMS.
	totalRequestLimit int
	// Codes tried, per IP address and hour.
	addressVerificationLimit int
	// Refreshes, per IP address and hour. An app needs 4 per hour, and many
	// phones can share one mobile IP address.
	addressRefreshLimit int
	// Phone numbers of app-store reviewers, each with its fixed code. They get
	// no SMS.
	testCodeMap map[string]string
}

// codeReturningEnvironments send no real SMS, so testers get the code in the
// answer. It lists where that is allowed, not where it is forbidden: a missing,
// misspelled or new APP_ENV must never give codes away. There is no variable to
// change it, on purpose.
var codeReturningEnvironments = []config.Environment{config.Local, config.Testing, "development"}

func loadSignInSettings(appEnv *config.Env, environmentName config.Environment) (*signInSettings, error) {
	loadedSettings := &signInSettings{
		isCodeReturned:           slices.Contains(codeReturningEnvironments, environmentName),
		addressRequestLimit:      appEnv.Int("OTP_REQUESTS_PER_IP", 20),
		totalRequestLimit:        appEnv.Int("OTP_REQUESTS_TOTAL", 1000),
		addressVerificationLimit: appEnv.Int("OTP_VERIFICATIONS_PER_IP", 100),
		addressRefreshLimit:      appEnv.Int("TOKEN_REFRESHES_PER_IP", 2000),
		testCodeMap:              map[string]string{},
	}
	if min(loadedSettings.addressRequestLimit, loadedSettings.totalRequestLimit, loadedSettings.addressVerificationLimit, loadedSettings.addressRefreshLimit) < 1 {
		return nil, fmt.Errorf("OTP_REQUESTS_PER_IP, OTP_REQUESTS_TOTAL, OTP_VERIFICATIONS_PER_IP and TOKEN_REFRESHES_PER_IP must be at least 1")
	}

	for entryIndex, testEntry := range appEnv.List("OTP_TEST_NUMBERS") {
		phoneNumber, fixedCode, _ := strings.Cut(testEntry, ":")
		if !regexp.MustCompile(PHONE_NUMBER_PATTERN).MatchString(phoneNumber) || !regexp.MustCompile(OTP_CODE_PATTERN).MatchString(fixedCode) {
			// Without the entry itself, which may hold a working code.
			return nil, fmt.Errorf("OTP_TEST_NUMBERS: entry %d is not like +84901234567:123456", entryIndex+1)
		}
		loadedSettings.testCodeMap[phoneNumber] = fixedCode
	}

	return loadedSettings, nil
}
