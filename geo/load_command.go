package geo

import (
	"context"
	"io/fs"
	"maps"
	"slices"
	"strings"

	"go.laravel.com/console"
	"go.laravel.com/db"
)

const LOAD_COMMAND_NAME = "geo:load"

// loadUnits writes the provinces and wards that the program contains to the
// database. It can run again at any time.
type loadUnits struct{}

func (loadUnits) Name() string { return LOAD_COMMAND_NAME }
func (loadUnits) Description() string {
	return "Load the provinces and wards of Vietnam; safe to run again"
}

func (loadUnits) Run(ctx context.Context, commandConsole *console.Console) error {
	loadedUnits, err := saveUnitFiles(ctx, embeddedFiles)
	if err != nil {
		return err
	}
	commandConsole.Successf("Provinces: %s", loadedUnits.provinceChanges)
	commandConsole.Successf("Wards: %s", loadedUnits.wardChanges)
	for _, unitChanges := range []unitChanges{loadedUnits.provinceChanges, loadedUnits.wardChanges} {
		if len(unitChanges.missingCodes) > 0 {
			commandConsole.Warnf("In the database but no longer in the list, kept: %s", strings.Join(unitChanges.missingCodes, ", "))
		}
	}

	return nil
}

type loadResult struct {
	provinceChanges unitChanges
	wardChanges     unitChanges
}

// saveUnitFiles saves everything or nothing.
func saveUnitFiles(ctx context.Context, unitFiles fs.FS) (loadResult, error) {
	readProvinces, readWards, err := readUnitFiles(unitFiles)
	if err != nil {
		return loadResult{}, err
	}

	return db.TransactionValue(ctx, func(ctx context.Context) (loadResult, error) {
		provinceChanges, err := saveUnits(ctx, "geo.provinces", readProvinces, func(readProvince storedProvince) (string, db.Values) {
			return readProvince.Code, db.Values{"code": readProvince.Code, "name": readProvince.Name, "full_name": readProvince.FullName, "search_name": readProvince.SearchName}
		})
		if err != nil {
			return loadResult{}, err
		}
		wardChanges, err := saveUnits(ctx, "geo.wards", readWards, func(readWard storedWard) (string, db.Values) {
			return readWard.Code, db.Values{"code": readWard.Code, "province_code": readWard.ProvinceCode, "name": readWard.Name, "full_name": readWard.FullName, "search_name": readWard.SearchName}
		})

		return loadResult{provinceChanges: provinceChanges, wardChanges: wardChanges}, err
	})
}

// saveUnits writes only the rows that are new or different.
func saveUnits[Unit comparable](ctx context.Context, tableName string, readUnits []Unit, describeUnit func(Unit) (string, db.Values)) (unitChanges, error) {
	savedUnits, err := db.Table(tableName).Get[Unit](ctx)
	if err != nil {
		return unitChanges{}, err
	}
	savedUnitMap := map[string]Unit{}
	for _, savedUnit := range savedUnits {
		unitCode, _ := describeUnit(savedUnit)
		savedUnitMap[unitCode] = savedUnit
	}

	var foundChanges unitChanges
	var changedRows []db.Values
	for _, readUnit := range readUnits {
		unitCode, unitValues := describeUnit(readUnit)
		savedUnit, isSaved := savedUnitMap[unitCode]
		delete(savedUnitMap, unitCode)
		switch {
		case !isSaved:
			foundChanges.addedCount++
		case savedUnit != readUnit:
			foundChanges.updatedCount++
		default:
			foundChanges.unchangedCount++
			continue
		}
		changedRows = append(changedRows, unitValues)
	}
	foundChanges.missingCodes = slices.Sorted(maps.Keys(savedUnitMap))

	_, err = db.Table(tableName).Upsert(ctx, changedRows, []string{"code"}, nil)

	return foundChanges, err
}
