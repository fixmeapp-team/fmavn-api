package booking

import (
	"time"
	"uuid"

	"go.laravel.com/db"
)

type bookingStatus string

const (
	NEW_STATUS         bookingStatus = "new"
	ASSIGNED_STATUS    bookingStatus = "assigned"
	IN_PROGRESS_STATUS bookingStatus = "in_progress"
	CONFIRMING_STATUS  bookingStatus = "confirming"
	COMPLETED_STATUS   bookingStatus = "completed"
	CANCELED_STATUS    bookingStatus = "canceled"
)

var allStatuses = []bookingStatus{NEW_STATUS, ASSIGNED_STATUS, IN_PROGRESS_STATUS, CONFIRMING_STATUS, COMPLETED_STATUS, CANCELED_STATUS}

// closedStatuses are the statuses that a booking never leaves.
var closedStatuses = []bookingStatus{COMPLETED_STATUS, CANCELED_STATUS}

// bookingActor is who changed a booking.
type bookingActor string

const (
	CUSTOMER_ACTOR bookingActor = "customer"
	SYSTEM_ACTOR   bookingActor = "system"
)

// systemReason is why the system canceled a booking.
type systemReason string

const (
	NO_PARTNER_REASON      systemReason = "no_partner"
	ACCOUNT_DELETED_REASON systemReason = "account_deleted"
)

// CASH_PAYMENT is the only method that can be booked until online payment exists.
const CASH_PAYMENT = "cash"

// storedText is a jsonb column with a text by language code.
type storedText = db.JSON[map[string]string]

// storedBooking is a row of booking.bookings.
type storedBooking struct {
	ID        uuid.UUID
	AccountID uuid.UUID
	Code      string
	Status    bookingStatus

	ServiceID      string
	ServiceName    storedText
	OptionID       uuid.UUID
	OptionName     storedText
	ScheduledAt    time.Time
	WorkingMinutes *int

	// Pointers are empty after the personal data was removed.
	ContactName        *string
	ContactPhoneNumber *string
	ProvinceCode       string
	ProvinceName       string
	WardCode           string
	WardName           string
	Street             *string
	AddressNote        *string
	Latitude           *float64
	Longitude          *float64
	Note               *string

	PaymentMethod string
	Total         int64
	CanceledAt    *time.Time
	CanceledBy    *bookingActor
	// CancelReason is what a person wrote, SystemReason why the system canceled.
	CancelReason *string
	SystemReason *systemReason

	AccountDeletedAt      *time.Time
	PersonalDataRemovedAt *time.Time
	CreatedAt             time.Time
	UpdatedAt             time.Time
}

func (storedBooking) TableName() string { return "booking.bookings" }

// storedPriceLine is a row of booking.price_lines.
type storedPriceLine struct {
	BookingID  uuid.UUID  `db:"booking_id"`
	LineNumber int        `db:"line_number"`
	LineType   string     `db:"line_type"`
	AddOnID    *uuid.UUID `db:"add_on_id"`
	Name       storedText `db:"name"`
	Quantity   int        `db:"quantity"`
	UnitPrice  int64      `db:"unit_price"`
	Amount     int64      `db:"amount"`
}

// storedRequestKey is a row of booking.request_keys.
type storedRequestKey struct {
	ContentHash string    `db:"content_hash"`
	BookingID   uuid.UUID `db:"booking_id"`
	CreatedAt   time.Time `db:"created_at"`
}
