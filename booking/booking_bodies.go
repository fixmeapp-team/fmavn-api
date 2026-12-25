package booking

import (
	"context"
	"time"
	"uuid"

	"go.laravel.com/db"
	"go.laravel.com/web"

	"app/catalog"
	"app/system"
)

// bookingBody is the contract's Booking schema.
type bookingBody struct {
	ID             uuid.UUID           `json:"id"`
	Code           string              `json:"code"`
	Status         bookingStatus       `json:"status"`
	ServiceID      string              `json:"service_id"`
	ServiceName    map[string]string   `json:"service_name"`
	OptionID       uuid.UUID           `json:"option_id"`
	OptionName     map[string]string   `json:"option_name"`
	ScheduledAt    time.Time           `json:"scheduled_at"`
	WorkingMinutes *int                `json:"working_minutes"`
	Address        bookingAddressBody  `json:"address"`
	Note           *string             `json:"note"`
	PaymentMethod  string              `json:"payment_method"`
	Lines          []catalog.PriceLine `json:"lines"`
	Currency       string              `json:"currency"`
	Total          int64               `json:"total"`
	CanceledAt     *time.Time          `json:"canceled_at"`
	CanceledBy     *bookingActor       `json:"canceled_by"`
	CancelReason   *string             `json:"cancel_reason"`
	CreatedAt      time.Time           `json:"created_at"`
}

// bookingAddressBody is the contract's BookingAddress schema.
type bookingAddressBody struct {
	ContactName        *string  `json:"contact_name"`
	ContactPhoneNumber *string  `json:"contact_phone_number"`
	ProvinceCode       string   `json:"province_code"`
	ProvinceName       string   `json:"province_name"`
	WardCode           string   `json:"ward_code"`
	WardName           string   `json:"ward_name"`
	Street             *string  `json:"street"`
	Note               *string  `json:"note"`
	Latitude           *float64 `json:"latitude"`
	Longitude          *float64 `json:"longitude"`
}

// findPriceLines returns the lines of these bookings by booking, in their order.
func findPriceLines(ctx context.Context, savedBookings ...storedBooking) (map[uuid.UUID][]catalog.PriceLine, error) {
	linesByBooking := map[uuid.UUID][]catalog.PriceLine{}
	var bookingIds []uuid.UUID
	for _, savedBooking := range savedBookings {
		bookingIds = append(bookingIds, savedBooking.ID)
	}
	if len(bookingIds) == 0 {
		return linesByBooking, nil
	}
	savedLines, err := db.Table("booking.price_lines").WhereIn("booking_id", bookingIds).OrderBy("line_number").Get[storedPriceLine](ctx)
	if err != nil {
		return nil, err
	}
	for _, savedLine := range savedLines {
		linesByBooking[savedLine.BookingID] = append(linesByBooking[savedLine.BookingID], catalog.PriceLine{
			Type:      savedLine.LineType,
			Name:      savedLine.Name.V,
			Quantity:  savedLine.Quantity,
			Currency:  catalog.CURRENCY_CODE,
			UnitPrice: savedLine.UnitPrice,
			Amount:    savedLine.Amount,
		})
	}

	return linesByBooking, nil
}

// systemReasonTexts are shown to customers.
var systemReasonTexts = map[systemReason]system.TranslatedText{
	NO_PARTNER_REASON:      {"vi": "Không tìm được đối tác trước giờ bắt đầu", "en": "No partner was found before the start time"},
	ACCOUNT_DELETED_REASON: {"vi": "Tài khoản đã bị xóa", "en": "The account was deleted"},
}

func makeBookingBody(webRequest *web.Request, savedBooking storedBooking, priceLines []catalog.PriceLine) bookingBody {
	cancelReason := savedBooking.CancelReason
	if savedBooking.SystemReason != nil {
		cancelReason = new(system.ChooseText(webRequest, systemReasonTexts[*savedBooking.SystemReason]))
	}

	return bookingBody{
		ID:             savedBooking.ID,
		Code:           savedBooking.Code,
		Status:         savedBooking.Status,
		ServiceID:      savedBooking.ServiceID,
		ServiceName:    savedBooking.ServiceName.V,
		OptionID:       savedBooking.OptionID,
		OptionName:     savedBooking.OptionName.V,
		ScheduledAt:    savedBooking.ScheduledAt.UTC(),
		WorkingMinutes: savedBooking.WorkingMinutes,
		Address: bookingAddressBody{
			ContactName:        savedBooking.ContactName,
			ContactPhoneNumber: savedBooking.ContactPhoneNumber,
			ProvinceCode:       savedBooking.ProvinceCode,
			ProvinceName:       savedBooking.ProvinceName,
			WardCode:           savedBooking.WardCode,
			WardName:           savedBooking.WardName,
			Street:             savedBooking.Street,
			Note:               savedBooking.AddressNote,
			Latitude:           savedBooking.Latitude,
			Longitude:          savedBooking.Longitude,
		},
		Note:          savedBooking.Note,
		PaymentMethod: savedBooking.PaymentMethod,
		Lines:         priceLines,
		Currency:      catalog.CURRENCY_CODE,
		Total:         savedBooking.Total,
		CanceledAt:    convertToUtc(savedBooking.CanceledAt),
		CanceledBy:    savedBooking.CanceledBy,
		CancelReason:  cancelReason,
		CreatedAt:     savedBooking.CreatedAt.UTC(),
	}
}

func convertToUtc(optionalTime *time.Time) *time.Time {
	if optionalTime == nil {
		return nil
	}
	utcTime := optionalTime.UTC()

	return &utcTime
}
