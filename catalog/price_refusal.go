package catalog

import (
	"fmt"

	"app/support/apiproblems"
	"app/system"
)

// The contract's reasons why a choice cannot be booked.
const (
	NOT_AVAILABLE    = "not_available"
	DUPLICATE_CHOICE = "duplicate"
	TOO_MANY         = "too_many"
	NOT_OFFERED      = "not_offered"
	TOO_EARLY        = "too_early"
	TOO_LATE         = "too_late"
	CLOSED_DAY       = "closed_day"
	OUTSIDE_HOURS    = "outside_working_hours"
)

// refusalMessages are shown to customers. %s stands for the message values.
var refusalMessages = map[string]localizedText{
	NOT_AVAILABLE:    {"vi": "Lựa chọn này không còn nữa", "en": "This choice is no longer available"},
	DUPLICATE_CHOICE: {"vi": "Dịch vụ thêm này đã được chọn", "en": "This add-on is already chosen"},
	TOO_MANY:         {"vi": "Số lượng vượt quá mức cho phép", "en": "Choose a smaller quantity"},
	NOT_OFFERED:      {"vi": "Dịch vụ chưa có ở khu vực này", "en": "This service is not offered in this area yet"},
	TOO_EARLY:        {"vi": "Hãy chọn thời gian bắt đầu muộn hơn", "en": "Choose a later start time"},
	TOO_LATE:         {"vi": "Hãy chọn thời gian bắt đầu sớm hơn", "en": "Choose an earlier start time"},
	CLOSED_DAY:       {"vi": "Dịch vụ không hoạt động vào ngày này", "en": "This service is not offered on this day"},
	OUTSIDE_HOURS:    {"vi": "Hãy chọn giờ để công việc bắt đầu từ %s và kết thúc muộn nhất lúc %s", "en": "Choose a time so that the work starts at %s or later and ends by %s"},
}

// PriceRefusal says why a choice has no price, field by field.
type PriceRefusal struct {
	foundProblems []refusedField
}

type refusedField struct {
	fieldName   string
	refusalCode string
	// messageValues fill the gaps in the message.
	messageValues []any
}

func (priceRefusal *PriceRefusal) Error() string {
	return "the service cannot be booked like this: " + priceRefusal.foundProblems[0].fieldName + " " + priceRefusal.foundProblems[0].refusalCode
}

// ConvertToProblem makes the `422 validation_failed` of the contract, with
// messages in the language of the customer.
func (priceRefusal *PriceRefusal) ConvertToProblem(languageCode string) error {
	fieldProblems := priceRefusal.ListFieldProblems(languageCode)

	return apiproblems.NewFieldProblems(fieldProblems[0], fieldProblems[1:]...)
}

// ListFieldProblems is for endpoints that find more problems than these. There
// is always at least one.
func (priceRefusal *PriceRefusal) ListFieldProblems(languageCode string) []apiproblems.FieldProblem {
	var fieldProblems []apiproblems.FieldProblem
	for _, foundProblem := range priceRefusal.foundProblems {
		refusalText, isTranslated := refusalMessages[foundProblem.refusalCode][languageCode]
		if !isTranslated {
			refusalText = refusalMessages[foundProblem.refusalCode][system.DEFAULT_LANGUAGE]
		}
		fieldProblems = append(fieldProblems, apiproblems.FieldProblem{Field: foundProblem.fieldName, Code: foundProblem.refusalCode, Message: fmt.Sprintf(refusalText, foundProblem.messageValues...)})
	}

	return fieldProblems
}

func (priceRefusal *PriceRefusal) addProblem(fieldName string, refusalCode string, messageValues ...any) {
	priceRefusal.foundProblems = append(priceRefusal.foundProblems, refusedField{fieldName: fieldName, refusalCode: refusalCode, messageValues: messageValues})
}
