// Package vietnamtime says what day and time it is for our customers.
package vietnamtime

import "time"

// Zone is Vietnamese time. Vietnam has no summer time, so it needs no time zone
// database.
var Zone = time.FixedZone("Asia/Ho_Chi_Minh", 7*60*60)
