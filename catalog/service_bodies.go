package catalog

import "uuid"

// CURRENCY_CODE is the only currency: every price is in whole đồng.
const CURRENCY_CODE = "VND"

// weekDayNames are the contract's WeekDay values for 1 (Monday) to 7 (Sunday).
var weekDayNames = []string{"monday", "tuesday", "wednesday", "thursday", "friday", "saturday", "sunday"}

// serviceBody is the contract's Service schema.
type serviceBody struct {
	ID                   string        `json:"id"`
	Name                 localizedText `json:"name"`
	Description          localizedText `json:"description,omitempty"`
	IconURL              *string       `json:"icon_url"`
	ImageURL             *string       `json:"image_url"`
	ProvinceCodes        []string      `json:"province_codes"`
	WeekDays             []string      `json:"week_days"`
	MinimumNoticeMinutes int           `json:"minimum_notice_minutes"`
	MaximumDaysAhead     *int          `json:"maximum_days_ahead"`
	EarliestStartTime    string        `json:"earliest_start_time"`
	LatestEndTime        string        `json:"latest_end_time"`
}

// serviceDetailBody is the contract's ServiceDetail schema.
type serviceDetailBody struct {
	serviceBody
	PropertyTypes []propertyTypeBody `json:"property_types"`
	Options       []optionBody       `json:"options"`
	AddOns        []addOnBody        `json:"add_ons"`
	Badges        []badgeBody        `json:"badges"`
}

// propertyTypeBody is the contract's PropertyType schema.
type propertyTypeBody struct {
	ID   string        `json:"id"`
	Name localizedText `json:"name"`
}

// optionBody is the contract's ServiceOption schema.
type optionBody struct {
	ID             uuid.UUID     `json:"id"`
	Name           localizedText `json:"name"`
	Description    localizedText `json:"description,omitempty"`
	PropertyTypeID *string       `json:"property_type_id"`
	WorkingMinutes *int          `json:"working_minutes"`
	Currency       string        `json:"currency"`
	Price          int64         `json:"price"`
}

// addOnBody is the contract's AddOn schema.
type addOnBody struct {
	ID              uuid.UUID     `json:"id"`
	Name            localizedText `json:"name"`
	Description     localizedText `json:"description,omitempty"`
	IconURL         *string       `json:"icon_url"`
	WorkingMinutes  int           `json:"working_minutes"`
	MaximumQuantity int           `json:"maximum_quantity"`
	Currency        string        `json:"currency"`
	Price           int64         `json:"price"`
}

// badgeBody is the contract's ServiceBadge schema.
type badgeBody struct {
	Name        localizedText `json:"name"`
	Description localizedText `json:"description,omitempty"`
	IconURL     *string       `json:"icon_url"`
}

func buildServiceBody(foundService storedService) serviceBody {
	weekDays := []string{}
	for _, weekDay := range foundService.WeekDays.V {
		weekDays = append(weekDays, weekDayNames[weekDay-1])
	}

	return serviceBody{
		ID:                   foundService.ID,
		Name:                 readText(foundService.Name),
		Description:          readOptionalText(foundService.Description),
		IconURL:              foundService.IconURL,
		ImageURL:             foundService.ImageURL,
		ProvinceCodes:        foundService.ProvinceCodes.V,
		WeekDays:             weekDays,
		MinimumNoticeMinutes: foundService.MinimumNoticeMinutes,
		MaximumDaysAhead:     foundService.MaximumDaysAhead,
		EarliestStartTime:    foundService.EarliestStartTime,
		LatestEndTime:        foundService.LatestEndTime,
	}
}

func buildPropertyTypeBody(foundType storedPropertyType) propertyTypeBody {
	return propertyTypeBody{ID: foundType.ID, Name: readText(foundType.Name)}
}

func buildOptionBody(foundOption storedOption) optionBody {
	return optionBody{
		ID:             foundOption.ID,
		Name:           readText(foundOption.Name),
		Description:    readOptionalText(foundOption.Description),
		PropertyTypeID: foundOption.PropertyTypeID,
		WorkingMinutes: foundOption.WorkingMinutes,
		Currency:       CURRENCY_CODE,
		Price:          foundOption.Price,
	}
}

func buildAddOnBody(foundAddOn storedAddOn) addOnBody {
	return addOnBody{
		ID:              foundAddOn.ID,
		Name:            readText(foundAddOn.Name),
		Description:     readOptionalText(foundAddOn.Description),
		IconURL:         foundAddOn.IconURL,
		WorkingMinutes:  foundAddOn.WorkingMinutes,
		MaximumQuantity: foundAddOn.MaximumQuantity,
		Currency:        CURRENCY_CODE,
		Price:           foundAddOn.Price,
	}
}

func buildBadgeBody(foundBadge storedBadge) badgeBody {
	return badgeBody{Name: readText(foundBadge.Name), Description: readOptionalText(foundBadge.Description), IconURL: foundBadge.IconURL}
}

func convertItems[Row any, Item any](foundRows []Row, convertRow func(Row) Item) []Item {
	convertedItems := []Item{}
	for _, foundRow := range foundRows {
		convertedItems = append(convertedItems, convertRow(foundRow))
	}

	return convertedItems
}
