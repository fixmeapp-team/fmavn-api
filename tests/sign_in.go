package tests

import (
	"encoding/json"
	"net/http"
	"testing"

	"go.laravel.com/laraveltest"
	"go.laravel.com/webtest"
)

// SignIn signs in to the customer app and returns a client that sends the
// access token. A new phone number gets a new account.
func SignIn(t testing.TB, client *laraveltest.Client, phoneNumber string) *laraveltest.Client {
	t.Helper()

	signInBody := map[string]any{"phone_number": phoneNumber, "app": "customer"}
	codeResponse := client.PostJSON("/v1/auth/otp", signInBody).AssertStatus(http.StatusAccepted)
	signInBody["code"] = ReadField[string](t, codeResponse, "test_code")
	tokenResponse := client.PostJSON("/v1/auth/otp/verify", signInBody).AssertStatus(http.StatusOK)

	return client.WithToken(ReadField[string](t, tokenResponse, "access_token"))
}

// ReadField returns a top-level field of a JSON answer.
func ReadField[T any](t testing.TB, jsonResponse *webtest.Response, fieldName string) T {
	t.Helper()

	var responseFields map[string]json.RawMessage
	var fieldValue T
	if err := json.Unmarshal([]byte(jsonResponse.Body), &responseFields); err != nil {
		t.Fatalf("%v: %s", err, jsonResponse.Body)
	}
	if err := json.Unmarshal(responseFields[fieldName], &fieldValue); err != nil {
		t.Fatalf("%s: %v: %s", fieldName, err, jsonResponse.Body)
	}

	return fieldValue
}
