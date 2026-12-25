package customer

import (
	"net/http"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/validation"
	"go.laravel.com/validation/rule"

	"app/geo"
	"app/identity"
	"app/support/apiproblems"
	"app/support/textrules"
)

const (
	PROVINCE_CODE_PATTERN    = "^[0-9]{2}$"
	WARD_CODE_PATTERN        = "^[0-9]{5}$"
	PROPERTY_TYPE_ID_PATTERN = "^[a-z][a-z0-9_]*$"
)

var (
	phoneNumberRule = rule.Regex(identity.PHONE_NUMBER_PATTERN).Message("Enter a Vietnamese mobile number, such as +84901234567")

	errEmptyChange  = apiproblems.NewCodedProblem(http.StatusBadRequest, "bad_request", "Send at least one field to change")
	errHalfMapPoint = apiproblems.NewCodedProblem(http.StatusBadRequest, "bad_request", "Send latitude and longitude together")
)

// addressBody is the contract's Address schema.
type addressBody struct {
	ID                 uuid.UUID `json:"id"`
	Name               string    `json:"name"`
	ContactName        string    `json:"contact_name"`
	ContactPhoneNumber string    `json:"contact_phone_number"`
	ProvinceCode       string    `json:"province_code"`
	ProvinceName       string    `json:"province_name"`
	WardCode           string    `json:"ward_code"`
	WardName           string    `json:"ward_name"`
	Street             string    `json:"street"`
	Note               *string   `json:"note"`
	Latitude           float64   `json:"latitude"`
	Longitude          float64   `json:"longitude"`
	PropertyTypeID     *string   `json:"property_type_id"`
	CreatedAt          time.Time `json:"created_at"`
}

func makeAddressBody(savedAddress storedAddress, wardNames geo.WardNames) addressBody {
	return addressBody{
		ID:                 savedAddress.ID,
		Name:               savedAddress.Name,
		ContactName:        savedAddress.ContactName,
		ContactPhoneNumber: savedAddress.ContactPhoneNumber,
		ProvinceCode:       savedAddress.ProvinceCode,
		ProvinceName:       wardNames.ProvinceName,
		WardCode:           savedAddress.WardCode,
		WardName:           wardNames.WardName,
		Street:             savedAddress.Street,
		Note:               savedAddress.Note,
		Latitude:           savedAddress.Latitude,
		Longitude:          savedAddress.Longitude,
		PropertyTypeID:     savedAddress.PropertyTypeID,
		CreatedAt:          savedAddress.CreatedAt.UTC(),
	}
}

// addressCreateBody is the contract's AddressCreate schema. The map point has
// pointers to tell a missing number from 0.
type addressCreateBody struct {
	Name               string   `json:"name"`
	ContactName        string   `json:"contact_name"`
	ContactPhoneNumber string   `json:"contact_phone_number"`
	ProvinceCode       string   `json:"province_code"`
	WardCode           string   `json:"ward_code"`
	Street             string   `json:"street"`
	Note               *string  `json:"note"`
	Latitude           *float64 `json:"latitude"`
	Longitude          *float64 `json:"longitude"`
	PropertyTypeID     *string  `json:"property_type_id"`
}

func (createBody *addressCreateBody) Rules() validation.Rules {
	return validation.For(createBody,
		rule.Field(&createBody.Name, rule.Bail, rule.Required, textrules.ReadableText{}, rule.Max(50)),
		rule.Field(&createBody.ContactName, rule.Bail, rule.Required, textrules.ReadableText{}, rule.Max(100)),
		rule.Field(&createBody.ContactPhoneNumber, rule.Bail, rule.Required, phoneNumberRule),
		rule.Field(&createBody.ProvinceCode, rule.Bail, rule.Required, rule.Regex(PROVINCE_CODE_PATTERN)),
		rule.Field(&createBody.WardCode, rule.Bail, rule.Required, rule.Regex(WARD_CODE_PATTERN)),
		rule.Field(&createBody.Street, rule.Bail, rule.Required, textrules.ReadableText{}, rule.Max(200)),
		rule.Field(&createBody.Note, rule.Bail, textrules.ReadableText{AllowLines: true}, rule.Max(500)),
		rule.Field(&createBody.Latitude, rule.Bail, rule.Required, rule.Between(-90, 90)),
		rule.Field(&createBody.Longitude, rule.Bail, rule.Required, rule.Between(-180, 180)),
		rule.Field(&createBody.PropertyTypeID, rule.Bail, textrules.ReadableText{}, rule.Regex(PROPERTY_TYPE_ID_PATTERN), rule.Max(50)),
	)
}

func (createBody *addressCreateBody) makeAddress(accountId uuid.UUID) storedAddress {
	return storedAddress{
		AccountID:          accountId,
		Name:               createBody.Name,
		ContactName:        createBody.ContactName,
		ContactPhoneNumber: createBody.ContactPhoneNumber,
		ProvinceCode:       createBody.ProvinceCode,
		WardCode:           createBody.WardCode,
		Street:             createBody.Street,
		Note:               createBody.Note,
		Latitude:           *createBody.Latitude,
		Longitude:          *createBody.Longitude,
		PropertyTypeID:     createBody.PropertyTypeID,
	}
}

// addressUpdateBody is the contract's AddressUpdate schema. A field that is
// missing is not Present; one that is null has a nil Value.
type addressUpdateBody struct {
	Name               validation.Sometimes[string]   `json:"name"`
	ContactName        validation.Sometimes[string]   `json:"contact_name"`
	ContactPhoneNumber validation.Sometimes[string]   `json:"contact_phone_number"`
	ProvinceCode       validation.Sometimes[string]   `json:"province_code"`
	WardCode           validation.Sometimes[string]   `json:"ward_code"`
	Street             validation.Sometimes[string]   `json:"street"`
	Note               validation.Sometimes[*string]  `json:"note"`
	Latitude           validation.Sometimes[*float64] `json:"latitude"`
	Longitude          validation.Sometimes[*float64] `json:"longitude"`
	PropertyTypeID     validation.Sometimes[*string]  `json:"property_type_id"`
}

func (updateBody *addressUpdateBody) Rules() validation.Rules {
	return validation.For(updateBody,
		rule.Field(&updateBody.Name, rule.Bail, rule.Required, textrules.ReadableText{}, rule.Max(50)),
		rule.Field(&updateBody.ContactName, rule.Bail, rule.Required, textrules.ReadableText{}, rule.Max(100)),
		rule.Field(&updateBody.ContactPhoneNumber, rule.Bail, rule.Required, phoneNumberRule),
		rule.Field(&updateBody.ProvinceCode, rule.Bail, rule.Required, rule.Regex(PROVINCE_CODE_PATTERN)),
		rule.Field(&updateBody.WardCode, rule.Bail, rule.Required, rule.Regex(WARD_CODE_PATTERN)),
		rule.Field(&updateBody.Street, rule.Bail, rule.Required, textrules.ReadableText{}, rule.Max(200)),
		rule.Field(&updateBody.Note, rule.Bail, textrules.ReadableText{AllowLines: true}, rule.Max(500)),
		rule.Field(&updateBody.Latitude, rule.Bail, rule.Required, rule.Between(-90, 90)),
		rule.Field(&updateBody.Longitude, rule.Bail, rule.Required, rule.Between(-180, 180)),
		rule.Field(&updateBody.PropertyTypeID, rule.Bail, textrules.ReadableText{}, rule.Regex(PROPERTY_TYPE_ID_PATTERN), rule.Max(50)),
	)
}

// listChangedValues returns the columns to change, by name.
func (updateBody *addressUpdateBody) listChangedValues() db.Values {
	changedValues := db.Values{}
	for columnName, changedField := range map[string]interface{ OptionalValue() (any, bool) }{
		"name":                 updateBody.Name,
		"contact_name":         updateBody.ContactName,
		"contact_phone_number": updateBody.ContactPhoneNumber,
		"province_code":        updateBody.ProvinceCode,
		"ward_code":            updateBody.WardCode,
		"street":               updateBody.Street,
		"note":                 updateBody.Note,
		"latitude":             updateBody.Latitude,
		"longitude":            updateBody.Longitude,
		"property_type_id":     updateBody.PropertyTypeID,
	} {
		if changedValue, isPresent := changedField.OptionalValue(); isPresent {
			changedValues[columnName] = changedValue
		}
	}

	return changedValues
}
