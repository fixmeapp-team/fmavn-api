package geo

// mapArea is a rectangle on the map, in degrees.
type mapArea struct {
	southLatitude, northLatitude float64
	westLongitude, eastLongitude float64
}

// vietnamAreas cover the mainland with the islands near it, and the special
// zones Hoàng Sa and Trường Sa.
var vietnamAreas = []mapArea{
	{southLatitude: 8.0, northLatitude: 23.5, westLongitude: 102.0, eastLongitude: 110.0},
	{southLatitude: 6.0, northLatitude: 17.5, westLongitude: 110.0, eastLongitude: 118.0},
}

// IsPointInVietnam is a rough check: it finds swapped, empty and faraway
// points, but accepts some in the neighboring countries.
func IsPointInVietnam(latitude float64, longitude float64) bool {
	for _, vietnamArea := range vietnamAreas {
		if latitude >= vietnamArea.southLatitude && latitude <= vietnamArea.northLatitude &&
			longitude >= vietnamArea.westLongitude && longitude <= vietnamArea.eastLongitude {
			return true
		}
	}

	return false
}
