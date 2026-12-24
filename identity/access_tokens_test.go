package identity_test

import (
	"encoding/base64"
	"encoding/json"
	"net/http"
	"slices"
	"strings"
	"testing"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"go.laravel.com/config"
	"go.laravel.com/laraveltest"
	"go.laravel.com/model"

	laravel "go.laravel.com"

	"app/bootstrap"
	"app/identity"
	"app/tests"
	"app/tests/contract"
)

func TestValidTokenIdentifiesTheCaller(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	callerAccount := createAccount(t, client, FIRST_PHONE, identity.PARTNER_ROLE, identity.CUSTOMER_ROLE)
	createAccount(t, client, SECOND_PHONE, identity.CUSTOMER_ROLE)
	sessionTokens := startSession(t, client, callerAccount.ID)

	client.WithToken(sessionTokens.AccessToken).GetJSON(CALLER_PATH).
		AssertStatus(http.StatusOK).
		AssertExactJSON(callerBody{
			AccountId: callerAccount.ID.String(),
			RoleItems: []identity.AccountRole{identity.CUSTOMER_ROLE, identity.PARTNER_ROLE},
		})
}

func TestIssuedTokensMatchTheContract(t *testing.T) {
	client := tests.New(t).Freeze()
	sessionTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE).ID)

	tokensJson, err := json.Marshal(sessionTokens)
	if err != nil {
		t.Fatal(err)
	}
	contract.AssertMatchesSchema(t, "SessionTokens", string(tokensJson))

	issuedAt := client.Now().UTC().Truncate(time.Second)
	if !sessionTokens.AccessTokenExpiresAt.Equal(issuedAt.Add(15 * time.Minute)) {
		t.Errorf("access token expires at %v, issued at %v", sessionTokens.AccessTokenExpiresAt, issuedAt)
	}
	if !sessionTokens.RefreshTokenExpiresAt.Equal(issuedAt.Add(30 * 24 * time.Hour)) {
		t.Errorf("refresh token expires at %v, issued at %v", sessionTokens.RefreshTokenExpiresAt, issuedAt)
	}
}

func TestMissingOrMalformedTokenIsRejected(t *testing.T) {
	client := tests.New(t, withCallerRoute)

	assertUnauthenticated(t, client.GetJSON(CALLER_PATH))
	for _, wrongToken := range []string{"x", "a.b.c", strings.Repeat("a", 5000)} {
		assertUnauthenticated(t, client.WithToken(wrongToken).GetJSON(CALLER_PATH))
	}
}

func TestTokenExpiresAfterFifteenMinutes(t *testing.T) {
	client := tests.New(t, withCallerRoute).FreezeSecond()
	sessionTokens := startSession(t, client, createAccount(t, client, FIRST_PHONE).ID)

	client.Travel(15*time.Minute - time.Second).WithToken(sessionTokens.AccessToken).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)
	assertProblem(t, client.Travel(time.Second).WithToken(sessionTokens.AccessToken).GetJSON(CALLER_PATH), http.StatusUnauthorized, "token_expired")
}

// The last character of a signature holds unused bits: only strict decoding
// notices a change there, so every position is tried.
func TestChangedTokenIsRejected(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	accessToken := startSession(t, client, createAccount(t, client, FIRST_PHONE).ID).AccessToken

	client.WithToken(accessToken).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)
	for byteOffset := range len(accessToken) {
		if accessToken[byteOffset] == '.' {
			continue
		}
		replacementByte := byte('A')
		if accessToken[byteOffset] == 'A' {
			replacementByte = 'B'
		}
		changedToken := []byte(accessToken)
		changedToken[byteOffset] = replacementByte
		assertUnauthenticated(t, client.WithToken(string(changedToken)).GetJSON(CALLER_PATH))
	}
	assertUnauthenticated(t, client.WithToken(changeUnusedBits(t, accessToken)).GetJSON(CALLER_PATH))
}

func TestTokenOfAnotherKeyIsRejected(t *testing.T) {
	client := tests.New(t, withCallerRoute, withSigningKeys(createEncodedKey(t)))
	otherClient := tests.New(t, withSigningKeys(createEncodedKey(t)))
	foreignToken := startSession(t, otherClient, createAccount(t, otherClient, FIRST_PHONE).ID).AccessToken

	assertUnauthenticated(t, client.WithToken(foreignToken).GetJSON(CALLER_PATH))
}

func TestOtherAlgorithmsAreRejected(t *testing.T) {
	client := tests.New(t, withCallerRoute)
	accessToken := startSession(t, client, createAccount(t, client, FIRST_PHONE).ID).AccessToken
	var tokenClaims jwt.MapClaims
	genuineToken, _, err := jwt.NewParser().ParseUnverified(accessToken, &tokenClaims)
	if err != nil {
		t.Fatal(err)
	}

	signingCases := map[string]struct {
		signingMethod jwt.SigningMethod
		signingSecret any
	}{
		"none":  {jwt.SigningMethodNone, jwt.UnsafeAllowNoneSignatureType},
		"HS256": {jwt.SigningMethodHS256, []byte("any secret")},
	}
	for caseName, signingCase := range signingCases {
		forgedToken := jwt.NewWithClaims(signingCase.signingMethod, tokenClaims)
		forgedToken.Header["kid"] = genuineToken.Header["kid"]
		tokenText, err := forgedToken.SignedString(signingCase.signingSecret)
		if err != nil {
			t.Fatal(caseName, err)
		}
		assertUnauthenticated(t, client.WithToken(tokenText).GetJSON(CALLER_PATH))
	}
}

func TestEndedSessionOrAccountIsRejectedAtOnce(t *testing.T) {
	stateCases := map[string]struct {
		changeSql   string
		httpStatus  int
		problemCode string
	}{
		"revoked session":              {"update identity.sessions set revoked_at = now()", 401, "unauthenticated"},
		"removed session":              {"delete from identity.sessions", 401, "unauthenticated"},
		"disabled account":             {"update identity.accounts set account_status = 'disabled'", 403, "account_disabled"},
		"deleted account":              {"update identity.accounts set deleted_at = now()", 401, "unauthenticated"},
		"disabled and deleted account": {"update identity.accounts set deleted_at = now(), account_status = 'disabled'", 401, "unauthenticated"},
	}
	for caseName, stateCase := range stateCases {
		t.Run(caseName, func(t *testing.T) {
			client := tests.New(t, withCallerRoute)
			signedInClient := client.WithToken(startSession(t, client, createAccount(t, client, FIRST_PHONE).ID).AccessToken)
			signedInClient.GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)

			executeSql(t, client, stateCase.changeSql)

			assertProblem(t, signedInClient.GetJSON(CALLER_PATH), stateCase.httpStatus, stateCase.problemCode)
		})
	}
}

func TestPreviousKeyStillWorks(t *testing.T) {
	previousKey, currentKey := createEncodedKey(t), createEncodedKey(t)
	client := tests.New(t, withCallerRoute, withSigningKeys(currentKey, previousKey))
	accountId := createAccount(t, client, FIRST_PHONE).ID
	newToken := startSession(t, client, accountId).AccessToken
	client.WithToken(newToken).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)

	// The same session, with a token signed before the key was replaced.
	oldToken := resignToken(t, newToken, previousKey)
	client.WithToken(oldToken).GetJSON(CALLER_PATH).AssertStatus(http.StatusOK)

	withoutPrevious := tests.New(t, withCallerRoute, withSigningKeys(currentKey))
	assertUnauthenticated(t, withoutPrevious.WithToken(oldToken).GetJSON(CALLER_PATH))
}

func TestTokensHoldNoSecretsOrPersonalData(t *testing.T) {
	client := tests.New(t)
	callerAccount := createAccount(t, client, FIRST_PHONE)
	sessionTokens := startSession(t, client, callerAccount.ID)

	savedSession, err := model.Query[identity.StoredSession]().Sole(client.Context())
	if err != nil {
		t.Fatal(err)
	}
	if savedSession.RefreshTokenHash != identity.HashRefreshToken(sessionTokens.RefreshToken) || savedSession.RefreshTokenHash == sessionTokens.RefreshToken {
		t.Errorf("stored %q for the refresh token", savedSession.RefreshTokenHash)
	}

	claimsJson, err := base64.RawURLEncoding.DecodeString(strings.Split(sessionTokens.AccessToken, ".")[1])
	if err != nil {
		t.Fatal(err)
	}
	var tokenClaims map[string]any
	if err := json.Unmarshal(claimsJson, &tokenClaims); err != nil {
		t.Fatal(err)
	}
	var claimNames []string
	for claimName := range tokenClaims {
		claimNames = append(claimNames, claimName)
	}
	slices.Sort(claimNames)
	if !slices.Equal(claimNames, []string{"exp", "iat", "sid", "sub"}) {
		t.Errorf("the token holds %v", claimNames)
	}
}

func TestStartWithoutUsableKeyFails(t *testing.T) {
	keyCases := map[string]struct {
		variableMap map[string]string
		wantError   string
	}{
		"production without key": {map[string]string{"APP_ENV": "production"}, "ACCESS_TOKEN_KEY is not set"},
		"staging without key":    {map[string]string{"APP_ENV": "staging"}, "ACCESS_TOKEN_KEY is not set"},
		"broken key":             {map[string]string{"APP_ENV": "local", "ACCESS_TOKEN_KEY": "c2VjcmV0"}, "ACCESS_TOKEN_KEY: the key is not a PKCS #8 private key"},
		"broken previous key":    {map[string]string{"APP_ENV": "local", "ACCESS_TOKEN_PREVIOUS_KEYS": "%"}, "ACCESS_TOKEN_PREVIOUS_KEYS: the key is not valid base64"},
	}
	for caseName, keyCase := range keyCases {
		t.Run(caseName, func(t *testing.T) {
			appOptions := bootstrap.Options()
			appOptions.Env = config.NewEnv(keyCase.variableMap)
			_, err := laravel.New(appOptions)
			if err == nil || !strings.Contains(err.Error(), keyCase.wantError) {
				t.Errorf("got error %v, want %q", err, keyCase.wantError)
			}
		})
	}
}

func TestKeyCommandPrintsUsableKey(t *testing.T) {
	keyLine := strings.TrimSpace(tests.New(t).Command(identity.KEY_COMMAND_NAME).AssertSuccessful().Stdout)
	encodedKey, hasVariable := strings.CutPrefix(keyLine, "ACCESS_TOKEN_KEY=")
	if !hasVariable {
		t.Fatalf("printed %q", keyLine)
	}

	tests.New(t, withSigningKeys(encodedKey))
}

func withSigningKeys(currentKey string, previousKeys ...string) laraveltest.Option {
	return laraveltest.Env(map[string]string{
		"ACCESS_TOKEN_KEY":           currentKey,
		"ACCESS_TOKEN_PREVIOUS_KEYS": strings.Join(previousKeys, ","),
	})
}

func createEncodedKey(t testing.TB) string {
	t.Helper()

	encodedKey, err := identity.GenerateEncodedKey()
	if err != nil {
		t.Fatal(err)
	}

	return encodedKey
}

// changeUnusedBits returns a token that a lenient base64 decoder reads as the
// same signature.
func changeUnusedBits(t testing.TB, accessToken string) string {
	t.Helper()

	signatureText := accessToken[strings.LastIndex(accessToken, ".")+1:]
	wantBytes, _ := base64.RawURLEncoding.DecodeString(signatureText)
	for _, lastCharacter := range "ABCDEFGHIJKLMNOPQRSTUVWXYZabcdefghijklmnopqrstuvwxyz0123456789-_" {
		changedText := signatureText[:len(signatureText)-1] + string(lastCharacter)
		gotBytes, _ := base64.RawURLEncoding.DecodeString(changedText)
		if changedText != signatureText && slices.Equal(gotBytes, wantBytes) {
			return strings.TrimSuffix(accessToken, signatureText) + changedText
		}
	}
	t.Fatal("no equal signature found")

	return ""
}

// resignToken signs what a token says with another key.
func resignToken(t testing.TB, tokenText string, encodedKey string) string {
	t.Helper()

	resignedText, err := identity.ResignToken(tokenText, encodedKey)
	if err != nil {
		t.Fatal(err)
	}

	return resignedText
}
