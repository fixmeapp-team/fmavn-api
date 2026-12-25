package booking

import (
	"context"
	"fmt"
	"time"

	"go.laravel.com/db"

	"app/support/vietnamtime"
)

// takeNextCode returns the next number for people, such as FMA-2612-0042. The
// counter starts again every Vietnamese month. Other bookings wait for the
// counter until the transaction ends, so call this late.
func takeNextCode(txContext context.Context, currentTime time.Time) (string, error) {
	monthCode := currentTime.In(vietnamtime.Zone).Format("0601")
	nextNumber, err := db.SelectOne[int64](txContext, `
		insert into booking.number_counters (month_code, last_number) values (?, 1)
		on conflict (month_code) do update set last_number = number_counters.last_number + 1
		returning last_number`, monthCode)

	return fmt.Sprintf("FMA-%s-%04d", monthCode, nextNumber), err
}
