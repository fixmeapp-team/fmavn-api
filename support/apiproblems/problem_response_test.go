package apiproblems

import (
	"errors"
	"fmt"
	"net/http"
	"testing"

	"go.laravel.com/validation"
	"go.laravel.com/web"
)

type expiredCodeError struct{}

func (expiredCodeError) Error() string          { return "the code has expired" }
func (expiredCodeError) GetProblemCode() string { return "otp_expired" }

func TestFindProblemCodeUsesStatusMap(t *testing.T) {
	statusCases := map[int]string{
		http.StatusBadRequest:          "bad_request",
		http.StatusUnauthorized:        "unauthenticated",
		http.StatusNotFound:            "not_found",
		http.StatusUnprocessableEntity: "validation_failed",
		http.StatusTooManyRequests:     "rate_limited",
		http.StatusInternalServerError: "internal_error",
	}
	for httpStatus, wantCode := range statusCases {
		if gotCode := findProblemCode(errors.New("plain"), httpStatus); gotCode != wantCode {
			t.Errorf("status %d: got %q, want %q", httpStatus, gotCode, wantCode)
		}
	}
}

func TestFindProblemCodePrefersDomainCode(t *testing.T) {
	wrappedError := fmt.Errorf("verifying sign-in: %w", expiredCodeError{})

	if gotCode := findProblemCode(wrappedError, http.StatusUnprocessableEntity); gotCode != "otp_expired" {
		t.Errorf("got %q, want otp_expired", gotCode)
	}
}

func TestConvertStatusTextHandlesUnmappedStatus(t *testing.T) {
	statusCases := map[int]string{
		http.StatusTeapot:             "im_a_teapot",
		http.StatusRequestTimeout:     "request_timeout",
		http.StatusRequestURITooLong:  "request_uri_too_long",
		599:                           "http_error",
		http.StatusPreconditionFailed: "precondition_failed",
	}
	for httpStatus, wantCode := range statusCases {
		if gotCode := convertStatusText(httpStatus); gotCode != wantCode {
			t.Errorf("status %d: got %q, want %q", httpStatus, gotCode, wantCode)
		}
	}
}

func TestCollectFieldProblemsListsEachMessage(t *testing.T) {
	var invalidFields validation.Errors
	invalidFields.Add("phone_number", "The phone number must start with +84.")
	invalidFields.Add("phone_number", "The phone number is too short.")
	invalidFields.Add("app", "The app must be customer or partner.")

	gotProblems := collectFieldProblems(fmt.Errorf("signing in: %w", &web.InputError{Fields: invalidFields}))

	wantProblems := []FieldProblem{
		{Field: "phone_number", Code: FIELD_ERROR_CODE, Message: "The phone number must start with +84."},
		{Field: "phone_number", Code: FIELD_ERROR_CODE, Message: "The phone number is too short."},
		{Field: "app", Code: FIELD_ERROR_CODE, Message: "The app must be customer or partner."},
	}
	if fmt.Sprint(gotProblems) != fmt.Sprint(wantProblems) {
		t.Errorf("got %v, want %v", gotProblems, wantProblems)
	}
}

func TestCollectFieldProblemsIgnoresOtherErrors(t *testing.T) {
	if gotProblems := collectFieldProblems(errors.New("database down")); gotProblems != nil {
		t.Errorf("got %v, want nil", gotProblems)
	}
}
