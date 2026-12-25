package booking

import (
	"context"
	"errors"
	"slices"
	"time"
	"uuid"

	"go.laravel.com/date"
	"go.laravel.com/db"
	"go.laravel.com/event"
	"go.laravel.com/model"

	"app/catalog"
	"app/customer"
	"app/identity"
)

// MAXIMUM_OPEN_BOOKINGS is the most that one customer can have at a time.
const MAXIMUM_OPEN_BOOKINGS = 10

// BookingCreated is dispatched after a booking was saved, for telling people
// and finding a partner.
type BookingCreated struct {
	BookingId uuid.UUID
}

// bookingOrder is what a customer wants to book.
type bookingOrder struct {
	accountId     uuid.UUID
	serviceId     string
	optionId      uuid.UUID
	addOns        []catalog.AddOnChoice
	addressId     uuid.UUID
	scheduledAt   time.Time
	customerNote  *string
	paymentMethod string
	// expectedTotal is only compared, never saved.
	expectedTotal int64
}

// createBooking saves everything in one transaction, or nothing. A refused
// request leaves its key and its number free.
func createBooking(ctx context.Context, newOrder bookingOrder, requestKey string, contentHash string) (savedBooking storedBooking, err error) {
	err = db.Transaction(ctx, func(txContext context.Context) error {
		// The same customer books one after the other. That makes the key and the
		// limit safe for requests that arrive together.
		if err := identity.LockActiveAccount(txContext, newOrder.accountId); err != nil {
			return err
		}
		earlierId, err := findRequestBooking(txContext, newOrder.accountId, requestKey, contentHash)
		if err != nil {
			return err
		}
		if earlierId != nil {
			savedBooking, err = queryBookings(newOrder.accountId).WhereEq("id", *earlierId).First(txContext)

			return err
		}

		preparedBooking, currentPrice, err := prepareBooking(txContext, newOrder)
		if err != nil {
			return err
		}
		openCount, err := queryBookings(newOrder.accountId).WhereNotIn("status", closedStatuses).Count(txContext)
		if err != nil {
			return err
		}
		if openCount >= MAXIMUM_OPEN_BOOKINGS {
			return errTooManyBookings
		}
		if currentPrice.Total != newOrder.expectedTotal {
			return priceChange{currentPrice: currentPrice}
		}
		if savedBooking, err = saveBooking(txContext, preparedBooking, currentPrice, newOrder.addOns); err != nil {
			return err
		}
		if err := saveRequestKey(txContext, newOrder.accountId, requestKey, contentHash, savedBooking.ID); err != nil {
			return err
		}

		return event.Dispatch(txContext, BookingCreated{BookingId: savedBooking.ID})
	})

	return savedBooking, err
}

// queryBookings is the start of every query for a customer, so that nobody
// reaches a booking of somebody else.
func queryBookings(accountId uuid.UUID) *model.Builder[storedBooking] {
	return model.Query[storedBooking]().WhereEq("account_id", accountId)
}

// prepareBooking checks the choice and copies names and address. What is wrong
// comes back as a *bookingRefusal.
func prepareBooking(ctx context.Context, newOrder bookingOrder) (storedBooking, catalog.ServicePrice, error) {
	var foundRefusal bookingRefusal
	serviceName, isVisible, err := catalog.FindServiceName(ctx, newOrder.serviceId)
	if err != nil {
		return storedBooking{}, catalog.ServicePrice{}, err
	}
	if !isVisible {
		foundRefusal.refusedFields = append(foundRefusal.refusedFields, hiddenService)
	}
	chosenAddress, err := customer.FindAddress(ctx, newOrder.accountId, newOrder.addressId)
	hasAddress := !db.IsNotFound(err)
	if err != nil && hasAddress {
		return storedBooking{}, catalog.ServicePrice{}, err
	}
	if !hasAddress {
		foundRefusal.refusedFields = append(foundRefusal.refusedFields, missingAddress)
	}
	if newOrder.paymentMethod != CASH_PAYMENT {
		foundRefusal.refusedFields = append(foundRefusal.refusedFields, closedPayment)
	}

	var currentPrice catalog.ServicePrice
	if isVisible && hasAddress {
		currentPrice, err = catalog.CalculatePrice(ctx, newOrder.serviceId, catalog.PriceChoice{
			OptionID: newOrder.optionId, AddOns: newOrder.addOns, ProvinceCode: chosenAddress.ProvinceCode, ScheduledAt: newOrder.scheduledAt,
		})
		if priceRefusal, isRefused := errors.AsType[*catalog.PriceRefusal](err); isRefused {
			foundRefusal.priceRefusal = priceRefusal
		} else if err != nil {
			return storedBooking{}, catalog.ServicePrice{}, err
		}
	}
	if !foundRefusal.isEmpty() {
		return storedBooking{}, catalog.ServicePrice{}, &foundRefusal
	}

	return storedBooking{
		AccountID:   newOrder.accountId,
		Status:      NEW_STATUS,
		ServiceID:   newOrder.serviceId,
		ServiceName: storedText{V: serviceName},
		OptionID:    newOrder.optionId,
		OptionName:  storedText{V: currentPrice.Lines[0].Name},
		// The precision of the database, so every answer shows the same time.
		ScheduledAt:        newOrder.scheduledAt.Truncate(time.Microsecond),
		WorkingMinutes:     currentPrice.WorkingMinutes,
		ContactName:        &chosenAddress.ContactName,
		ContactPhoneNumber: &chosenAddress.ContactPhoneNumber,
		ProvinceCode:       chosenAddress.ProvinceCode,
		ProvinceName:       chosenAddress.ProvinceName,
		WardCode:           chosenAddress.WardCode,
		WardName:           chosenAddress.WardName,
		Street:             &chosenAddress.Street,
		AddressNote:        chosenAddress.Note,
		Latitude:           &chosenAddress.Latitude,
		Longitude:          &chosenAddress.Longitude,
		Note:               newOrder.customerNote,
		PaymentMethod:      newOrder.paymentMethod,
		Total:              currentPrice.Total,
	}, currentPrice, nil
}

func saveBooking(txContext context.Context, newBooking storedBooking, currentPrice catalog.ServicePrice, addOnChoices []catalog.AddOnChoice) (storedBooking, error) {
	bookingCode, err := takeNextCode(txContext, date.Now(txContext))
	if err != nil {
		return storedBooking{}, err
	}
	newBooking.Code = bookingCode
	if err := model.Create(txContext, &newBooking); err != nil {
		return storedBooking{}, err
	}

	remainingAddOns := slices.Clone(addOnChoices)
	for lineIndex, priceLine := range currentPrice.Lines {
		lineValues := db.Values{
			"booking_id": newBooking.ID, "line_number": lineIndex + 1, "line_type": priceLine.Type, "add_on_id": nil,
			"name": storedText{V: priceLine.Name}, "quantity": priceLine.Quantity, "unit_price": priceLine.UnitPrice, "amount": priceLine.Amount,
		}
		// The price lists the add-ons in the order of the choices.
		if priceLine.Type == "add_on" {
			lineValues["add_on_id"] = remainingAddOns[0].AddOnID
			remainingAddOns = remainingAddOns[1:]
		}
		if err := db.Table("booking.price_lines").Insert(txContext, lineValues); err != nil {
			return storedBooking{}, err
		}
	}

	return newBooking, recordStatusChange(txContext, statusChange{
		bookingId: newBooking.ID, toStatus: NEW_STATUS, changedBy: CUSTOMER_ACTOR, accountId: &newBooking.AccountID,
	})
}
