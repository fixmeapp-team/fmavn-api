package geo

import (
	"context"

	"go.laravel.com/db"
)

// WardNames are the official names of a ward and its province.
type WardNames struct {
	WardCode     string `db:"ward_code"`
	WardName     string `db:"ward_name"`
	ProvinceName string `db:"province_name"`
}

// FindWardNames returns the names by ward code. Other modules save codes only
// and read the names here, so a corrected name shows everywhere.
func FindWardNames(ctx context.Context, wardCodes []string) (map[string]WardNames, error) {
	namesByCode := map[string]WardNames{}
	if len(wardCodes) == 0 {
		return namesByCode, nil
	}
	foundNames, err := db.Table("geo.wards").
		Join("geo.provinces", "provinces.code", "=", "wards.province_code").
		SelectRaw("wards.code as ward_code, wards.full_name as ward_name, provinces.full_name as province_name").
		WhereIn("wards.code", wardCodes).
		Get[WardNames](ctx)
	if err != nil {
		return nil, err
	}
	for _, wardNames := range foundNames {
		namesByCode[wardNames.WardCode] = wardNames
	}

	return namesByCode, nil
}
