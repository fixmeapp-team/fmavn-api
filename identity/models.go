package identity

import (
	"time"
	"uuid"

	"go.laravel.com/date"
)

// AccountRole is what an account may act as.
type AccountRole string

const (
	CUSTOMER_ROLE AccountRole = "customer"
	PARTNER_ROLE  AccountRole = "partner"
)

type accountStatus string

const (
	ACTIVE_STATUS   accountStatus = "active"
	DISABLED_STATUS accountStatus = "disabled"
)

// clientApp is the app a person signs in to. It has the same values as the
// roles, because the app decides which role an account gets.
type clientApp string

const (
	CUSTOMER_APP clientApp = "customer"
	PARTNER_APP  clientApp = "partner"
)

type storedAccount struct {
	ID            uuid.UUID
	PhoneNumber   *string
	DisplayName   *string
	Email         *string
	Language      string `db:",default"`
	Gender        *string
	BirthOn       *date.Date
	AccountStatus accountStatus `db:",default"`
	CreatedAt     time.Time
	UpdatedAt     time.Time
	DeletedAt     *time.Time

	PersonalDataRemovedAt *time.Time
}

func (storedAccount) TableName() string {
	return "identity.accounts"
}

type storedSession struct {
	ID               uuid.UUID
	AccountID        uuid.UUID
	ClientApp        clientApp
	RefreshTokenHash string
	ExpiresAt        time.Time
	RevokedAt        *time.Time
	CreatedAt        time.Time
	UpdatedAt        time.Time
}

func (storedSession) TableName() string {
	return "identity.sessions"
}
