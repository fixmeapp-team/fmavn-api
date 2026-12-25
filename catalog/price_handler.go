package catalog

import (
	"errors"
	"time"
	"uuid"

	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"
	"go.laravel.com/web"

	"app/support/apiproblems"
	"app/system"
)

// priceRequestBody is the contract's PriceRequest schema. It has no amounts: a
// price that an app sends is never read.
type priceRequestBody struct {
	OptionID     uuid.UUID         `json:"option_id"`
	AddOns       []addOnChoiceBody `json:"add_ons"`
	ProvinceCode string            `json:"province_code"`
	ScheduledAt  time.Time         `json:"scheduled_at"`
}

// addOnChoiceBody is the contract's AddOnChoice schema.
type addOnChoiceBody struct {
	AddOnID  uuid.UUID `json:"add_on_id"`
	Quantity int       `json:"quantity"`
}

func (requestBody *priceRequestBody) Rules() validation.Rules {
	return validation.For(requestBody,
		rule.Field(&requestBody.OptionID, rule.Required),
		rule.Field(&requestBody.AddOns, rule.Max(50)),
		rule.Field(&requestBody.ProvinceCode, rule.Bail, rule.Required, rule.Regex("^[0-9]{2}$")),
		rule.Field(&requestBody.ScheduledAt, rule.Required),
	)
}

func (choiceBody *addOnChoiceBody) Rules() validation.Rules {
	return validation.For(choiceBody,
		rule.Field(&choiceBody.AddOnID, rule.Required),
		rule.Field(&choiceBody.Quantity, rule.Required, rule.Min(1)),
	)
}

func showServicePrice(webRequest *web.Request) *web.Response {
	requestBody, err := webRequest.Validate[priceRequestBody]()
	if err != nil {
		return web.Fail(apiproblems.ConvertToBadRequest(err))
	}

	priceChoice := PriceChoice{OptionID: requestBody.OptionID, ProvinceCode: requestBody.ProvinceCode, ScheduledAt: requestBody.ScheduledAt}
	for _, choiceBody := range requestBody.AddOns {
		priceChoice.AddOns = append(priceChoice.AddOns, AddOnChoice(choiceBody))
	}
	calculatedPrice, err := CalculatePrice(webRequest, webRequest.PathValue("service_id"), priceChoice)
	if priceRefusal, isRefused := errors.AsType[*PriceRefusal](err); isRefused {
		return web.Fail(priceRefusal.ConvertToProblem(system.ChooseLanguage(webRequest)))
	}
	if err != nil {
		return web.Fail(err)
	}

	return web.JSON(calculatedPrice)
}
