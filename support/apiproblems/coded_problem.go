package apiproblems

import "go.laravel.com/web"

// CodedProblem is an error with an HTTP status and a problem code of the
// contract, for the cases where the status alone does not say enough.
type CodedProblem struct {
	problemCode string
	webError    *web.Error
}

// NewCodedProblem makes an error that renders with this status, code and
// detail. The detail is shown to the caller.
func NewCodedProblem(httpStatus int, problemCode string, detailText string) *CodedProblem {
	return &CodedProblem{problemCode: problemCode, webError: &web.Error{Status: httpStatus, Message: detailText}}
}

func (codedProblem *CodedProblem) Error() string {
	return codedProblem.webError.Error()
}

func (codedProblem *CodedProblem) GetProblemCode() string {
	return codedProblem.problemCode
}

// Unwrap gives the framework the status and the public message.
func (codedProblem *CodedProblem) Unwrap() error {
	return codedProblem.webError
}
