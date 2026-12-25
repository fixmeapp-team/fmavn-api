package catalog

import (
	"context"
	"fmt"
	"slices"
	"time"
	"uuid"

	"go.laravel.com/date"
)

// vietnamZone never changes its offset, so it needs no time zone database.
var vietnamZone = time.FixedZone("Asia/Ho_Chi_Minh", 7*60*60)

// PriceChoice is what a customer wants to book.
type PriceChoice struct {
	OptionID     uuid.UUID
	AddOns       []AddOnChoice
	ProvinceCode string
	ScheduledAt  time.Time
}

// AddOnChoice is an add-on with its quantity.
type AddOnChoice struct {
	AddOnID  uuid.UUID
	Quantity int
}

// ServicePrice is the contract's ServicePrice schema.
type ServicePrice struct {
	Lines          []PriceLine `json:"lines"`
	WorkingMinutes *int        `json:"working_minutes"`
	Currency       string      `json:"currency"`
	Total          int64       `json:"total"`
}

// PriceLine is the contract's PriceLine schema. Amounts are whole đồng.
type PriceLine struct {
	Type      string        `json:"type"`
	Name      localizedText `json:"name"`
	Quantity  int           `json:"quantity"`
	Currency  string        `json:"currency"`
	UnitPrice int64         `json:"unit_price"`
	Amount    int64         `json:"amount"`
}

// CalculatePrice is the only place that calculates the price of a service. The
// contract describes the rules (POST /v1/services/{service_id}/price). A choice
// that cannot be booked returns a *PriceRefusal.
func CalculatePrice(ctx context.Context, serviceId string, priceChoice PriceChoice) (ServicePrice, error) {
	chosenService, err := findVisibleService(ctx, serviceId)
	if err != nil {
		return ServicePrice{}, err
	}
	visibleOptions, err := queryVisibleOptions(serviceId).Get[storedOption](ctx)
	if err != nil {
		return ServicePrice{}, err
	}
	visibleAddOns, err := listVisibleAddOns(ctx, serviceId)
	if err != nil {
		return ServicePrice{}, err
	}

	var priceRefusal PriceRefusal
	optionIndex := slices.IndexFunc(visibleOptions, func(visibleOption storedOption) bool { return visibleOption.ID == priceChoice.OptionID })
	if optionIndex < 0 {
		priceRefusal.addProblem("option_id", NOT_AVAILABLE)
	}
	chosenAddOns := checkAddOns(priceChoice.AddOns, visibleAddOns, &priceRefusal)
	if !slices.Contains(chosenService.ProvinceCodes.V, priceChoice.ProvinceCode) {
		priceRefusal.addProblem("province_code", NOT_OFFERED)
	}
	var chosenOption *storedOption
	if optionIndex >= 0 {
		chosenOption = &visibleOptions[optionIndex]
	}
	localStart := priceChoice.ScheduledAt.In(vietnamZone)
	workMinutes := countWorkMinutes(chosenOption, priceChoice.AddOns, visibleAddOns)
	isWithin, err := isWithinHours(chosenService, localStart, workMinutes)
	if err != nil {
		return ServicePrice{}, err
	}
	if refusalCode := checkStart(chosenService, localStart, date.Now(ctx).In(vietnamZone)); refusalCode != "" {
		priceRefusal.addProblem("scheduled_at", refusalCode)
	} else if !isWithin {
		priceRefusal.addProblem("scheduled_at", OUTSIDE_HOURS, chosenService.EarliestStartTime, chosenService.LatestEndTime)
	}
	if len(priceRefusal.foundProblems) > 0 {
		return ServicePrice{}, &priceRefusal
	}

	fittingSurcharges, err := listFittingSurcharges(ctx, serviceId, *chosenOption, localStart)
	if err != nil {
		return ServicePrice{}, err
	}

	return addUpPrice(*chosenOption, priceChoice.AddOns, chosenAddOns, fittingSurcharges), nil
}

// checkAddOns returns the chosen add-ons in the order of the choices.
func checkAddOns(addOnChoices []AddOnChoice, visibleAddOns []storedAddOn, priceRefusal *PriceRefusal) []storedAddOn {
	var chosenAddOns []storedAddOn
	for choiceIndex, addOnChoice := range addOnChoices {
		fieldPrefix := fmt.Sprintf("add_ons.%d.", choiceIndex)
		addOnIndex := slices.IndexFunc(visibleAddOns, func(visibleAddOn storedAddOn) bool { return visibleAddOn.ID == addOnChoice.AddOnID })
		if addOnIndex < 0 {
			priceRefusal.addProblem(fieldPrefix+"add_on_id", NOT_AVAILABLE)
			continue
		}
		chosenAddOn := visibleAddOns[addOnIndex]
		if slices.ContainsFunc(chosenAddOns, func(earlierAddOn storedAddOn) bool { return earlierAddOn.ID == chosenAddOn.ID }) {
			priceRefusal.addProblem(fieldPrefix+"add_on_id", DUPLICATE_CHOICE)
		}
		if addOnChoice.Quantity > chosenAddOn.MaximumQuantity {
			priceRefusal.addProblem(fieldPrefix+"quantity", TOO_MANY)
		}
		chosenAddOns = append(chosenAddOns, chosenAddOn)
	}

	return chosenAddOns
}

// checkStart returns why a job cannot start on this day or so soon, or nothing.
func checkStart(chosenService storedService, localStart time.Time, localNow time.Time) string {
	if localStart.Before(localNow.Add(time.Duration(chosenService.MinimumNoticeMinutes) * time.Minute)) {
		return TOO_EARLY
	}
	if chosenService.MaximumDaysAhead != nil {
		lastYear, lastMonth, lastDay := localNow.AddDate(0, 0, *chosenService.MaximumDaysAhead).Date()
		if !localStart.Before(time.Date(lastYear, lastMonth, lastDay+1, 0, 0, 0, 0, vietnamZone)) {
			return TOO_LATE
		}
	}
	// The catalog counts Sunday as 7, Go as 0.
	if weekDay := (int(localStart.Weekday())+6)%7 + 1; !slices.Contains(chosenService.WeekDays.V, weekDay) {
		return CLOSED_DAY
	}

	return ""
}

func addUpPrice(chosenOption storedOption, addOnChoices []AddOnChoice, chosenAddOns []storedAddOn, fittingSurcharges []storedSurcharge) ServicePrice {
	priceLines := []PriceLine{makePriceLine("option", chosenOption.Name, 1, chosenOption.Price)}
	var addOnMinutes int
	for choiceIndex, chosenAddOn := range chosenAddOns {
		chosenQuantity := addOnChoices[choiceIndex].Quantity
		priceLines = append(priceLines, makePriceLine("add_on", chosenAddOn.Name, chosenQuantity, chosenAddOn.Price))
		addOnMinutes += chosenQuantity * chosenAddOn.WorkingMinutes
	}
	for _, fittingSurcharge := range fittingSurcharges {
		// Half a đồng rounds up.
		percentageAmount := (chosenOption.Price*fittingSurcharge.BasisPoints + 5_000) / 10_000
		priceLines = append(priceLines, makePriceLine("surcharge", fittingSurcharge.Name, 1, fittingSurcharge.FixedAmount+percentageAmount))
	}

	calculatedPrice := ServicePrice{Lines: priceLines, Currency: CURRENCY_CODE}
	for _, priceLine := range priceLines {
		calculatedPrice.Total += priceLine.Amount
	}
	if chosenOption.WorkingMinutes != nil {
		allMinutes := *chosenOption.WorkingMinutes + addOnMinutes
		calculatedPrice.WorkingMinutes = &allMinutes
	}

	return calculatedPrice
}

func makePriceLine(lineType string, lineName storedText, lineQuantity int, unitPrice int64) PriceLine {
	return PriceLine{
		Type:      lineType,
		Name:      readText(lineName),
		Quantity:  lineQuantity,
		Currency:  CURRENCY_CODE,
		UnitPrice: unitPrice,
		Amount:    int64(lineQuantity) * unitPrice,
	}
}
