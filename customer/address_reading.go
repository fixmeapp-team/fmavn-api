package customer

import (
	"context"
	"uuid"

	"app/geo"
)

// Address is a saved address with everything that a booking copies.
type Address struct {
	ContactName        string
	ContactPhoneNumber string
	ProvinceCode       string
	ProvinceName       string
	WardCode           string
	WardName           string
	Street             string
	Note               *string
	Latitude           float64
	Longitude          float64
}

// FindAddress returns an address of this account. One of another account is not
// found (db.IsNotFound), like one that does not exist.
func FindAddress(ctx context.Context, accountId uuid.UUID, addressId uuid.UUID) (Address, error) {
	savedAddress, err := queryAddresses(accountId).WhereEq("id", addressId).First(ctx)
	if err != nil {
		return Address{}, err
	}
	namesByWard, err := geo.FindWardNames(ctx, []string{savedAddress.WardCode})
	if err != nil {
		return Address{}, err
	}
	wardNames := namesByWard[savedAddress.WardCode]

	return Address{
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
	}, nil
}
