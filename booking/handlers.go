package booking

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/catalog"
	"app/identity"
	"app/support/apiproblems"
	"app/support/textrules"
)

// bookingCreateBody is the contract's BookingCreate schema. ExpectedTotal is a
// pointer to tell a missing number from 0.
type bookingCreateBody struct {
	ServiceID     string            `json:"service_id"`
	OptionID      uuid.UUID         `json:"option_id"`
	AddOns        []addOnChoiceBody `json:"add_ons"`
	AddressID     uuid.UUID         `json:"address_id"`
	ScheduledAt   time.Time         `json:"scheduled_at"`
	Note          *string           `json:"note"`
	PaymentMethod string            `json:"payment_method"`
	ExpectedTotal *int64            `json:"expected_total"`
	Currency      string            `json:"currency"`
}

// addOnChoiceBody is the contract's AddOnChoice schema.
type addOnChoiceBody struct {
	AddOnID  uuid.UUID `json:"add_on_id"`
	Quantity int       `json:"quantity"`
}

func (createBody *bookingCreateBody) Rules() validation.Rules {
	return validation.For(createBody,
		rule.Field(&createBody.ServiceID, rule.Bail, rule.Required, rule.Regex("^[a-z][a-z0-9_]*$"), rule.Max(50)),
		rule.Field(&createBody.OptionID, rule.Required),
		rule.Field(&createBody.AddOns, rule.Max(50)),
		rule.Field(&createBody.AddressID, rule.Required),
		rule.Field(&createBody.ScheduledAt, rule.Required),
		rule.Field(&createBody.Note, rule.Bail, textrules.ReadableText{AllowLines: true}, rule.Max(1000)),
		rule.Field(&createBody.PaymentMethod, rule.Bail, rule.Required, rule.In("cash", "bank_transfer", "momo")),
		rule.Field(&createBody.ExpectedTotal, rule.Bail, rule.Required, rule.Min(0)),
		rule.Field(&createBody.Currency, rule.Bail, rule.Required, rule.In(catalog.CURRENCY_CODE)),
	)
}

func (choiceBody *addOnChoiceBody) Rules() validation.Rules {
	return validation.For(choiceBody,
		rule.Field(&choiceBody.AddOnID, rule.Required),
		rule.Field(&choiceBody.Quantity, rule.Required, rule.Min(1)),
	)
}

func (createBody *bookingCreateBody) makeOrder(accountId uuid.UUID) bookingOrder {
	newOrder := bookingOrder{
		accountId:     accountId,
		serviceId:     createBody.ServiceID,
		optionId:      createBody.OptionID,
		addressId:     createBody.AddressID,
		scheduledAt:   createBody.ScheduledAt,
		customerNote:  createBody.Note,
		paymentMethod: createBody.PaymentMethod,
		expectedTotal: *createBody.ExpectedTotal,
	}
	for _, choiceBody := range createBody.AddOns {
		newOrder.addOns = append(newOrder.addOns, catalog.AddOnChoice(choiceBody))
	}

	return newOrder
}

func bookService(webRequest *web.Request) *web.Response {
	requestKey, err := readRequestKey(webRequest)
	if err != nil {
		return web.Fail(err)
	}
	createBody, err := webRequest.Validate[bookingCreateBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}
	contentHash, err := hashContent(createBody)
	if err != nil {
		return web.Fail(err)
	}
	savedBooking, err := createBooking(webRequest, createBody.makeOrder(identity.GetCurrentAccount(webRequest).ID), requestKey, contentHash)
	if err != nil {
		return renderBookingError(webRequest, err)
	}

	return renderBooking(webRequest, savedBooking, http.StatusCreated)
}

func renderBooking(webRequest *web.Request, savedBooking storedBooking, httpStatus int) *web.Response {
	linesByBooking, err := findPriceLines(webRequest, savedBooking)
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(makeBookingBody(savedBooking, linesByBooking[savedBooking.ID])).WithStatus(httpStatus)
}
