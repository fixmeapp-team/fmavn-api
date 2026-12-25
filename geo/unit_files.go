package geo

import (
	"embed"
	"encoding/csv"
	"errors"
	"fmt"
	"io/fs"
	"regexp"
	"slices"
	"strings"
)

const (
	PROVINCES_FILE = "data/provinces.csv"
	WARDS_FILE     = "data/wards.csv"
)

//go:embed data/provinces.csv data/wards.csv
var embeddedFiles embed.FS

var (
	provinceCodePattern = regexp.MustCompile(`^[0-9]{2}$`)
	wardCodePattern     = regexp.MustCompile(`^[0-9]{5}$`)
)

// readUnitFiles reads and checks both lists, so that a broken file is refused
// before anything is saved. It reports every problem at once.
func readUnitFiles(unitFiles fs.FS) ([]storedProvince, []storedWard, error) {
	provinceRows, provinceError := readCsvFile(unitFiles, PROVINCES_FILE, []string{"code", "name", "full_name"})
	wardRows, wardError := readCsvFile(unitFiles, WARDS_FILE, []string{"code", "province_code", "name", "full_name"})
	if err := errors.Join(provinceError, wardError); err != nil {
		return nil, nil, err
	}

	var foundProblems []error
	knownProvinces := map[string]bool{}
	var readProvinces []storedProvince
	for _, csvRow := range provinceRows {
		readProvince := storedProvince{Code: csvRow[0], Name: csvRow[1], FullName: csvRow[2], SearchName: simplifyText(csvRow[1])}
		foundProblems = append(foundProblems, checkUnit(readProvince.Code, provinceCodePattern, readProvince.Name, readProvince.FullName, knownProvinces))
		knownProvinces[readProvince.Code] = true
		readProvinces = append(readProvinces, readProvince)
	}

	knownWards := map[string]bool{}
	var readWards []storedWard
	for _, csvRow := range wardRows {
		readWard := storedWard{Code: csvRow[0], ProvinceCode: csvRow[1], Name: csvRow[2], FullName: csvRow[3], SearchName: simplifyText(csvRow[2])}
		foundProblems = append(foundProblems, checkUnit(readWard.Code, wardCodePattern, readWard.Name, readWard.FullName, knownWards))
		if !knownProvinces[readWard.ProvinceCode] {
			foundProblems = append(foundProblems, fmt.Errorf("ward %q is in the unknown province %q", readWard.Code, readWard.ProvinceCode))
		}
		knownWards[readWard.Code] = true
		readWards = append(readWards, readWard)
	}

	return readProvinces, readWards, errors.Join(foundProblems...)
}

func checkUnit(unitCode string, codePattern *regexp.Regexp, unitName string, fullName string, knownCodes map[string]bool) error {
	if !codePattern.MatchString(unitCode) {
		return fmt.Errorf("%q is not a valid code", unitCode)
	}
	if knownCodes[unitCode] {
		return fmt.Errorf("%q is listed twice", unitCode)
	}
	if unitName == "" || !strings.HasSuffix(fullName, unitName) {
		return fmt.Errorf("%q: the full name %q does not end with the name %q", unitCode, fullName, unitName)
	}

	return nil
}

func readCsvFile(unitFiles fs.FS, filePath string, columnNames []string) ([][]string, error) {
	openedFile, err := unitFiles.Open(filePath)
	if err != nil {
		return nil, err
	}
	defer openedFile.Close()

	csvRows, err := csv.NewReader(openedFile).ReadAll()
	if err != nil {
		return nil, fmt.Errorf("%s: %w", filePath, err)
	}
	if len(csvRows) < 2 || !slices.Equal(csvRows[0], columnNames) {
		return nil, fmt.Errorf("%s needs the columns %v and at least one row", filePath, columnNames)
	}

	return csvRows[1:], nil
}
