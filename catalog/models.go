package catalog

import (
	"maps"
	"strings"
	"uuid"

	"go.laravel.com/db"
)

// localizedText is the contract's LocalizedText: text by language code.
type localizedText map[string]string

// storedText is a jsonb column with a localizedText.
type storedText = db.JSON[localizedText]

// storedService is a row of catalog.services.
type storedService struct {
	ID                   string            `db:"id"`
	Name                 storedText        `db:"name"`
	Description          *storedText       `db:"description"`
	IconURL              *string           `db:"icon_url"`
	ImageURL             *string           `db:"image_url"`
	ProvinceCodes        db.JSON[[]string] `db:"province_codes"`
	WeekDays             db.JSON[[]int]    `db:"week_days"`
	MinimumNoticeMinutes int               `db:"minimum_notice_minutes"`
	MaximumDaysAhead     *int              `db:"maximum_days_ahead"`
	EarliestStartTime    string            `db:"earliest_start_time"`
	LatestEndTime        string            `db:"latest_end_time"`
	SortOrder            int               `db:"sort_order"`
}

// storedPropertyType is a row of catalog.property_types.
type storedPropertyType struct {
	ID   string     `db:"id"`
	Name storedText `db:"name"`
}

// storedOption is a row of catalog.service_options.
type storedOption struct {
	ID             uuid.UUID   `db:"id"`
	PropertyTypeID *string     `db:"property_type_id"`
	Name           storedText  `db:"name"`
	Description    *storedText `db:"description"`
	WorkingMinutes *int        `db:"working_minutes"`
	Price          int64       `db:"price"`
}

// storedAddOn is a row of catalog.add_ons.
type storedAddOn struct {
	ID              uuid.UUID   `db:"id"`
	Name            storedText  `db:"name"`
	Description     *storedText `db:"description"`
	IconURL         *string     `db:"icon_url"`
	WorkingMinutes  int         `db:"working_minutes"`
	MaximumQuantity int         `db:"maximum_quantity"`
	Price           int64       `db:"price"`
}

// storedSurcharge is the part of a row of catalog.surcharges that a price needs.
type storedSurcharge struct {
	Name        storedText `db:"name"`
	FixedAmount int64      `db:"fixed_amount"`
	BasisPoints int64      `db:"basis_points"`
}

// storedBadge is a row of catalog.badges.
type storedBadge struct {
	Name        storedText  `db:"name"`
	Description *storedText `db:"description"`
	IconURL     *string     `db:"icon_url"`
}

// readText leaves out languages without text: the contract never sends an
// empty string, so apps can fall back to Vietnamese.
func readText(savedText storedText) localizedText {
	writtenText := maps.Clone(savedText.V)
	maps.DeleteFunc(writtenText, func(_ string, languageText string) bool {
		return strings.TrimSpace(languageText) == ""
	})

	return writtenText
}

func readOptionalText(savedText *storedText) localizedText {
	if savedText == nil {
		return nil
	}

	return readText(*savedText)
}
