// Package apiproblems renders every error response as RFC 9457 problem details,
// the error format of the API contract (fmavn-contracts, ProblemDetails schema).
package apiproblems

import (
	"errors"
	"net/http"
	"strings"

	"go.laravel.com/web"
)

const PROBLEM_MEDIA_TYPE = "application/problem+json"

// FIELD_ERROR_CODE is used for field errors from validation rules, because the
// framework reports each failed field with its messages but not the rule name.
const FIELD_ERROR_CODE = "invalid"

// ProblemDetails is the body of every 4xx and 5xx response.
type ProblemDetails struct {
	Type   string         `json:"type"`
	Title  string         `json:"title"`
	Status int            `json:"status"`
	Code   string         `json:"code"`
	Detail string         `json:"detail,omitempty"`
	Errors []FieldProblem `json:"errors,omitempty"`
	// Members are extra fields that the contract gives this problem.
	Members map[string]any `json:",embed"`
}

// FieldProblem is one invalid field or parameter inside a problem.
type FieldProblem struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

// CodedError lets a domain error choose its own stable problem code, such as
// "otp_expired", instead of the default code for its HTTP status.
type CodedError interface {
	error
	GetProblemCode() string
}

// DetailedError lets a domain error add fields to its problem, such as the new
// price of a "price_changed".
type DetailedError interface {
	error
	GetProblemMembers() map[string]any
}

var statusCodeMap = map[int]string{
	http.StatusBadRequest:          "bad_request",
	http.StatusUnauthorized:        "unauthenticated",
	http.StatusForbidden:           "forbidden",
	http.StatusNotFound:            "not_found",
	http.StatusMethodNotAllowed:    "method_not_allowed",
	http.StatusConflict:            "conflict",
	http.StatusUnprocessableEntity: "validation_failed",
	http.StatusTooManyRequests:     "rate_limited",
	http.StatusInternalServerError: "internal_error",
	http.StatusServiceUnavailable:  "service_unavailable",
}

// RespondWithProblem is the application's web.Errors Respond hook. It keeps the
// status and headers Laravel chose (such as Retry-After or Allow) and replaces
// the body with problem details.
func RespondWithProblem(r *web.Request, rendered *web.Response, err error) *web.Response {
	status := rendered.Status
	if status < http.StatusBadRequest {
		status = web.StatusOf(err)
	}

	problemCode := findProblemCode(err, status)
	problemBody := ProblemDetails{
		Type:   "/problems/" + problemCode,
		Title:  http.StatusText(status),
		Status: status,
		Code:   problemCode,
		Detail: web.PublicMessage(r, err),
		Errors: collectFieldProblems(err),
	}

	if detailedError, isDetailed := errors.AsType[DetailedError](err); isDetailed {
		problemBody.Members = detailedError.GetProblemMembers()
	}

	problemResponse := web.JSON(problemBody).WithStatus(status)
	for headerName, headerValues := range rendered.Header {
		if headerName == "Content-Type" || headerName == "Content-Length" {
			continue
		}
		problemResponse.Header[headerName] = headerValues
	}

	return problemResponse.WithHeader("Content-Type", PROBLEM_MEDIA_TYPE)
}

func findProblemCode(err error, status int) string {
	if codedError, isCoded := errors.AsType[CodedError](err); isCoded {
		return codedError.GetProblemCode()
	}
	if knownCode, isKnown := statusCodeMap[status]; isKnown {
		return knownCode
	}

	return convertStatusText(status)
}

func collectFieldProblems(err error) []FieldProblem {
	if problemList, isList := errors.AsType[*fieldProblemList](err); isList {
		return problemList.fieldProblems
	}
	inputError, isInput := errors.AsType[*web.InputError](err)
	if !isInput {
		return nil
	}

	var fieldProblems []FieldProblem
	for fieldName, fieldMessages := range inputError.Fields.All() {
		for _, fieldMessage := range fieldMessages {
			fieldProblems = append(fieldProblems, FieldProblem{Field: fieldName, Code: FIELD_ERROR_CODE, Message: fieldMessage})
		}
	}

	return fieldProblems
}

func convertStatusText(status int) string {
	statusText := strings.ToLower(http.StatusText(status))
	if statusText == "" {
		return "http_error"
	}

	return strings.NewReplacer(" ", "_", "-", "_", "'", "").Replace(statusText)
}
