package geo

// storedProvince is a row of geo.provinces.
type storedProvince struct {
	Code       string `db:"code"`
	Name       string `db:"name"`
	FullName   string `db:"full_name"`
	SearchName string `db:"search_name"`
}

// storedWard is a row of geo.wards.
type storedWard struct {
	Code         string `db:"code"`
	ProvinceCode string `db:"province_code"`
	Name         string `db:"name"`
	FullName     string `db:"full_name"`
	SearchName   string `db:"search_name"`
}
