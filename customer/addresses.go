package customer

import (
	"context"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/model"

	"app/catalog"
	"app/geo"
	"app/identity"
)

// MAXIMUM_ADDRESSES is the most that one account can save.
const MAXIMUM_ADDRESSES = 20

// queryAddresses is the start of every query, so that nobody reaches an address
// of somebody else.
func queryAddresses(accountId uuid.UUID) *model.Builder[storedAddress] {
	return model.Query[storedAddress]().WhereEq("account_id", accountId)
}

func createAddress(ctx context.Context, newAddress *storedAddress) error {
	return db.Transaction(ctx, func(txContext context.Context) error {
		if err := identity.LockActiveAccount(txContext, newAddress.AccountID); err != nil {
			return err
		}
		if err := checkAddress(txContext, *newAddress); err != nil {
			return err
		}
		savedCount, err := queryAddresses(newAddress.AccountID).Count(txContext)
		if err != nil {
			return err
		}
		if savedCount >= MAXIMUM_ADDRESSES {
			return errTooManyAddresses
		}

		return model.Create(txContext, newAddress)
	})
}

// updateAddress checks the address as it is after the change: a new province
// alone does not fit the ward that is saved.
func updateAddress(ctx context.Context, accountId uuid.UUID, addressId uuid.UUID, changedValues db.Values) (changedAddress storedAddress, err error) {
	err = db.Transaction(ctx, func(txContext context.Context) error {
		changedAddress, err = queryAddresses(accountId).WhereEq("id", addressId).LockForUpdate().First(txContext)
		if err != nil {
			return err
		}
		if err := model.Update(txContext, &changedAddress, changedValues); err != nil {
			return err
		}

		return checkAddress(txContext, changedAddress)
	})

	return changedAddress, err
}

// checkAddress covers the rules that need other data. It returns the first one
// that is broken.
func checkAddress(ctx context.Context, checkedAddress storedAddress) error {
	unknownProvinces, err := geo.FindUnknownProvinces(ctx, []string{checkedAddress.ProvinceCode})
	if err != nil {
		return err
	}
	if len(unknownProvinces) > 0 {
		return errUnknownProvince
	}
	isWardInProvince, err := geo.IsWardInProvince(ctx, checkedAddress.WardCode, checkedAddress.ProvinceCode)
	if err != nil {
		return err
	}
	if !isWardInProvince {
		return errWardNotInProvince
	}
	if !geo.IsPointInVietnam(checkedAddress.Latitude, checkedAddress.Longitude) {
		return errOutsideVietnam
	}
	if checkedAddress.PropertyTypeID == nil {
		return nil
	}
	isKnownType, err := catalog.IsPropertyType(ctx, *checkedAddress.PropertyTypeID)
	if err != nil {
		return err
	}
	if !isKnownType {
		return errUnknownPropertyType
	}

	return nil
}

// removeAddresses runs when an account is deleted. Nothing needs the addresses
// any more: bookings have their own copy.
func removeAddresses(ctx context.Context, deletedEvent identity.AccountDeleted) error {
	_, err := db.Exec(ctx, "delete from customer.addresses where account_id = ?", deletedEvent.AccountId)

	return err
}
