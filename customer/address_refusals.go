package customer

import (
	"errors"
	"net/http"

	"go.laravel.com/web"

	"app/support/apiproblems"
	"app/system"
)

// addressRefusal is one of the contract's reasons why an address cannot be
// saved, with a message for the customer.
type addressRefusal struct {
	fieldName   string
	refusalCode string
	messageText system.TranslatedText
}

var (
	errUnknownProvince = &addressRefusal{"province_code", "unknown",
		system.TranslatedText{"vi": "Tỉnh, thành phố này không tồn tại", "en": "This province does not exist"}}
	errWardNotInProvince = &addressRefusal{"ward_code", "not_in_province",
		system.TranslatedText{"vi": "Hãy chọn phường, xã thuộc tỉnh, thành phố này", "en": "Choose a ward of this province"}}
	errUnknownPropertyType = &addressRefusal{"property_type_id", "unknown",
		system.TranslatedText{"vi": "Loại nhà này không tồn tại", "en": "This kind of place does not exist"}}
	errOutsideVietnam = &addressRefusal{"latitude", "outside_vietnam",
		system.TranslatedText{"vi": "Hãy chọn vị trí trên bản đồ ở Việt Nam", "en": "Choose a place on the map in Vietnam"}}

	// tooManyText goes with 409: no field is wrong.
	errTooManyAddresses = errors.New("the account has as many addresses as allowed")
	tooManyText         = system.TranslatedText{
		"vi": "Bạn có thể lưu tối đa 20 địa chỉ. Hãy xóa bớt một địa chỉ trước",
		"en": "You can save up to 20 addresses. Delete one first",
	}
)

func (refusedAddress *addressRefusal) Error() string {
	return "the address cannot be saved: " + refusedAddress.fieldName + " " + refusedAddress.refusalCode
}

// renderAddressError answers in the language of the customer.
func renderAddressError(webRequest *web.Request, err error) *web.Response {
	if refusedAddress, isRefused := errors.AsType[*addressRefusal](err); isRefused {
		return web.Fail(apiproblems.NewFieldProblems(apiproblems.FieldProblem{
			Field:   refusedAddress.fieldName,
			Code:    refusedAddress.refusalCode,
			Message: system.ChooseText(webRequest, refusedAddress.messageText),
		}))
	}
	if errors.Is(err, errTooManyAddresses) {
		return web.Fail(apiproblems.NewCodedProblem(http.StatusConflict, "too_many_addresses", system.ChooseText(webRequest, tooManyText)))
	}

	return web.Fail(err)
}
