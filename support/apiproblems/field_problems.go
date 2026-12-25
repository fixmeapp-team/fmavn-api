package apiproblems

import (
	"net/http"

	"go.laravel.com/web"
)

// fieldProblemList is `422 validation_failed` with a code of its own for each
// field, for business rules that validation rules cannot express.
type fieldProblemList struct {
	fieldProblems []FieldProblem
	webError      *web.Error
}

// NewFieldProblems makes an error that lists these fields. The contract of the
// endpoint names the codes. The first message is also the detail.
func NewFieldProblems(firstProblem FieldProblem, otherProblems ...FieldProblem) error {
	return &fieldProblemList{
		fieldProblems: append([]FieldProblem{firstProblem}, otherProblems...),
		webError:      &web.Error{Status: http.StatusUnprocessableEntity, Message: firstProblem.Message},
	}
}

func (problemList *fieldProblemList) Error() string { return problemList.webError.Error() }

// Unwrap gives the framework the status and the public message.
func (problemList *fieldProblemList) Unwrap() error { return problemList.webError }
