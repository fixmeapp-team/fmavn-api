package booking

import (
	"errors"
	"net/http"

	"go.laravel.com/web"
	"golang.org/x/text/language"
	"golang.org/x/text/message"

	"app/catalog"
	"app/support/apiproblems"
	"app/system"
)

// Problems of the contract with 409. The texts are shown to customers.
var (
	errTooManyBookings = &bookingConflict{problemCode: "too_many_open_bookings", messageText: system.TranslatedText{
		"vi": "Bạn có thể có tối đa 10 đơn đang mở", "en": "You can have up to 10 open bookings"}}
	errKeyReused = &bookingConflict{problemCode: "idempotency_key_reused", messageText: system.TranslatedText{
		"vi": "Mã này thuộc về một yêu cầu khác. Hãy thử lại", "en": "This key belongs to another request. Make a new one"}}
)

// errInvalidState is `409 invalid_state`: the status does not allow the change.
var errInvalidState = &bookingConflict{problemCode: "invalid_state", messageText: system.TranslatedText{
	"vi": "Đơn này không thể hủy nữa", "en": "This booking can no longer be canceled"}}

// bookingConflict is a reason why a booking is not possible now.
type bookingConflict struct {
	problemCode string
	messageText system.TranslatedText
}

func (foundConflict *bookingConflict) Error() string {
	return "not possible now: " + foundConflict.problemCode
}

// priceChange says that the customer agreed to another total.
type priceChange struct {
	currentPrice catalog.ServicePrice
}

func (priceChange) Error() string { return "the price is not the one that the customer saw" }

// priceChangeProblem is `409 price_changed` with the new price.
type priceChangeProblem struct {
	*apiproblems.CodedProblem
	currentPrice catalog.ServicePrice
}

func (changeProblem priceChangeProblem) GetProblemMembers() map[string]any {
	return map[string]any{"price": changeProblem.currentPrice}
}

// The contract's reasons why a choice cannot be booked, next to those of the price.
var (
	hiddenService = refusedField{"service_id", catalog.NOT_AVAILABLE, system.TranslatedText{
		"vi": "Dịch vụ này không còn nữa", "en": "This service is no longer available"}}
	missingAddress = refusedField{"address_id", catalog.NOT_AVAILABLE, system.TranslatedText{
		"vi": "Địa chỉ này không còn nữa. Hãy chọn địa chỉ khác", "en": "This address is no longer there. Choose another one"}}
	closedPayment = refusedField{"payment_method", catalog.NOT_AVAILABLE, system.TranslatedText{
		"vi": "Hiện tại chỉ có thể trả bằng tiền mặt", "en": "Only cash is possible for now"}}
)

type refusedField struct {
	fieldName   string
	refusalCode string
	messageText system.TranslatedText
}

// bookingRefusal lists everything that is wrong with a choice. priceRefusal is
// nil when only our own checks found something.
type bookingRefusal struct {
	refusedFields []refusedField
	priceRefusal  *catalog.PriceRefusal
}

func (*bookingRefusal) Error() string { return "this choice cannot be booked" }

func (foundRefusal *bookingRefusal) isEmpty() bool {
	return len(foundRefusal.refusedFields) == 0 && foundRefusal.priceRefusal == nil
}

func (foundRefusal *bookingRefusal) convertToProblem(webRequest *web.Request) error {
	var fieldProblems []apiproblems.FieldProblem
	if foundRefusal.priceRefusal != nil {
		fieldProblems = foundRefusal.priceRefusal.ListFieldProblems(system.ChooseLanguage(webRequest))
	}
	for problemIndex := range fieldProblems {
		// The request has no province: it comes from the address.
		if fieldProblems[problemIndex].Field == "province_code" {
			fieldProblems[problemIndex].Field = "address_id"
		}
	}
	for _, foundField := range foundRefusal.refusedFields {
		fieldProblems = append(fieldProblems, apiproblems.FieldProblem{
			Field: foundField.fieldName, Code: foundField.refusalCode, Message: system.ChooseText(webRequest, foundField.messageText),
		})
	}

	return apiproblems.NewFieldProblems(fieldProblems[0], fieldProblems[1:]...)
}

// renderBookingError answers in the language of the customer.
func renderBookingError(webRequest *web.Request, err error) *web.Response {
	if foundRefusal, isRefused := errors.AsType[*bookingRefusal](err); isRefused {
		return web.Fail(foundRefusal.convertToProblem(webRequest))
	}
	if foundConflict, isConflict := errors.AsType[*bookingConflict](err); isConflict {
		return web.Fail(apiproblems.NewCodedProblem(http.StatusConflict, foundConflict.problemCode, system.ChooseText(webRequest, foundConflict.messageText)))
	}
	if foundChange, isChanged := errors.AsType[priceChange](err); isChanged {
		detailText := system.ChooseText(webRequest, system.TranslatedText{"vi": "Giá hiện tại là %d ₫", "en": "The price is now %d ₫"})
		numberPrinter := message.NewPrinter(language.Make(system.ChooseLanguage(webRequest)))

		return web.Fail(priceChangeProblem{
			CodedProblem: apiproblems.NewCodedProblem(http.StatusConflict, "price_changed", numberPrinter.Sprintf(detailText, foundChange.currentPrice.Total)),
			currentPrice: foundChange.currentPrice,
		})
	}

	return web.Fail(err)
}
