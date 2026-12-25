package customer

import (
	"time"
	"uuid"
)

// storedAddress is a row of customer.addresses.
type storedAddress struct {
	ID                 uuid.UUID
	AccountID          uuid.UUID
	Name               string
	ContactName        string
	ContactPhoneNumber string
	ProvinceCode       string
	WardCode           string
	Street             string
	Note               *string
	Latitude           float64
	Longitude          float64
	PropertyTypeID     *string
	CreatedAt          time.Time
	UpdatedAt          time.Time
}

func (storedAddress) TableName() string {
	return "customer.addresses"
}
