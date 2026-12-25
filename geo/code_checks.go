package geo

import (
	"context"
	"slices"

	"go.laravel.com/db"
)

// FindUnknownProvinces returns those of the codes that are not a province. Use
// it before saving province codes in another module.
func FindUnknownProvinces(ctx context.Context, provinceCodes []string) ([]string, error) {
	validCodes := slices.DeleteFunc(slices.Clone(provinceCodes), func(provinceCode string) bool {
		return !provinceCodePattern.MatchString(provinceCode)
	})
	var knownCodes []string
	if len(validCodes) > 0 {
		foundCodes, err := db.Table("geo.provinces").WhereIn("code", validCodes).Pluck[string](ctx, "code")
		if err != nil {
			return nil, err
		}
		knownCodes = foundCodes
	}

	return slices.DeleteFunc(slices.Clone(provinceCodes), func(provinceCode string) bool {
		return slices.Contains(knownCodes, provinceCode)
	}), nil
}

// IsWardInProvince reports whether the ward exists and belongs to the province.
func IsWardInProvince(ctx context.Context, wardCode string, provinceCode string) (bool, error) {
	if !wardCodePattern.MatchString(wardCode) || !provinceCodePattern.MatchString(provinceCode) {
		return false, nil
	}

	return db.Table("geo.wards").WhereEq("code", wardCode).WhereEq("province_code", provinceCode).Exists(ctx)
}
