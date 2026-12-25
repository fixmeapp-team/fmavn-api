package catalog

import (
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
)

// refusalMessages are shown to customers.
var refusalMessages = map[string]localizedText{
	NOT_AVAILABLE:    {"vi": "Lựa chọn này không còn nữa", "en": "This choice is no longer available"},
	DUPLICATE_CHOICE: {"vi": "Dịch vụ thêm này đã được chọn", "en": "This add-on is already chosen"},
	TOO_MANY:         {"vi": "Số lượng vượt quá mức cho phép", "en": "Choose a smaller quantity"},
	NOT_OFFERED:      {"vi": "Dịch vụ chưa có ở khu vực này", "en": "This service is not offered in this area yet"},
	TOO_EARLY:        {"vi": "Hãy chọn thời gian bắt đầu muộn hơn", "en": "Choose a later start time"},
	TOO_LATE:         {"vi": "Hãy chọn thời gian bắt đầu sớm hơn", "en": "Choose an earlier start time"},
	CLOSED_DAY:       {"vi": "Dịch vụ không hoạt động vào ngày này", "en": "This service is not offered on this day"},
}

// PriceRefusal says why a choice has no price, field by field.
type PriceRefusal struct {
	foundProblems []refusedField
}

type refusedField struct {
	fieldName   string
	refusalCode string
}

func (priceRefusal *PriceRefusal) Error() string {
	return "the service cannot be booked like this: " + priceRefusal.foundProblems[0].fieldName + " " + priceRefusal.foundProblems[0].refusalCode
}

// ConvertToProblem makes the `422 validation_failed` of the contract, with
// messages in the language of the customer.
func (priceRefusal *PriceRefusal) ConvertToProblem(languageCode string) error {
	var fieldProblems []apiproblems.FieldProblem
	for _, foundProblem := range priceRefusal.foundProblems {
		refusalText, isTranslated := refusalMessages[foundProblem.refusalCode][languageCode]
		if !isTranslated {
			refusalText = refusalMessages[foundProblem.refusalCode][system.DEFAULT_LANGUAGE]
		}
		fieldProblems = append(fieldProblems, apiproblems.FieldProblem{Field: foundProblem.fieldName, Code: foundProblem.refusalCode, Message: refusalText})
	}

	return apiproblems.NewFieldProblems(fieldProblems[0], fieldProblems[1:]...)
}

func (priceRefusal *PriceRefusal) addProblem(fieldName string, refusalCode string) {
	priceRefusal.foundProblems = append(priceRefusal.foundProblems, refusedField{fieldName: fieldName, refusalCode: refusalCode})
}
