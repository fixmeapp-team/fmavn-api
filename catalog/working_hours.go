package catalog

import "time"

// UNKNOWN_LENGTH_MINUTES is how long an option without working minutes counts
// (decided in FMA-80).
const UNKNOWN_LENGTH_MINUTES = 120

// isWithinHours reports whether the work starts and ends within the working
// hours of the service, on one day.
func isWithinHours(chosenService storedService, localStart time.Time, workMinutes int) (bool, error) {
	earliestStart, err := setTimeOfDay(localStart, chosenService.EarliestStartTime)
	if err != nil {
		return false, err
	}
	latestEnd, err := setTimeOfDay(localStart, chosenService.LatestEndTime)
	if err != nil {
		return false, err
	}
	localEnd := localStart.Add(time.Duration(workMinutes) * time.Minute)

	return !localStart.Before(earliestStart) && !localEnd.After(latestEnd), nil
}

// setTimeOfDay returns the moment on the day of localDay when a clock there
// shows this time, such as "07:00".
func setTimeOfDay(localDay time.Time, timeOfDay string) (time.Time, error) {
	parsedTime, err := time.Parse("15:04", timeOfDay)
	if err != nil {
		return time.Time{}, err
	}
	dayYear, dayMonth, monthDay := localDay.Date()

	return time.Date(dayYear, dayMonth, monthDay, parsedTime.Hour(), parsedTime.Minute(), 0, 0, localDay.Location()), nil
}

// countWorkMinutes adds up the option and its add-ons. An option that cannot be
// booked counts as nothing: it has a problem of its own.
func countWorkMinutes(chosenOption *storedOption, addOnChoices []AddOnChoice, visibleAddOns []storedAddOn) int {
	var workMinutes int
	if chosenOption != nil {
		workMinutes = UNKNOWN_LENGTH_MINUTES
		if chosenOption.WorkingMinutes != nil {
			workMinutes = *chosenOption.WorkingMinutes
		}
	}
	for _, addOnChoice := range addOnChoices {
		for _, visibleAddOn := range visibleAddOns {
			if visibleAddOn.ID == addOnChoice.AddOnID {
				workMinutes += min(addOnChoice.Quantity, visibleAddOn.MaximumQuantity) * visibleAddOn.WorkingMinutes
			}
		}
	}

	return workMinutes
}
