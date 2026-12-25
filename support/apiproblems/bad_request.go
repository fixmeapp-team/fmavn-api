package apiproblems

import (
	"errors"
	"net/http"

	"go.laravel.com/web"
)

// badRequestProblem turns field errors into `400 bad_request`. The framework
// answers them with 422, which the contract keeps for some endpoints only.
type badRequestProblem struct {
	inputError *web.InputError
}

// ConvertToBadRequest is for endpoints whose contract answers an invalid body
// with 400. The response still lists each field. Other errors stay as they are.
func ConvertToBadRequest(err error) error {
	if inputError, isInput := errors.AsType[*web.InputError](err); isInput {
		return &badRequestProblem{inputError: inputError}
	}

	return err
}

func (badRequest *badRequestProblem) Error() string   { return badRequest.inputError.Error() }
func (badRequest *badRequestProblem) StatusCode() int { return http.StatusBadRequest }
func (badRequest *badRequestProblem) Unwrap() error   { return badRequest.inputError }
