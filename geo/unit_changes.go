package geo

import "fmt"

// unitChanges says what loading one of the lists did.
type unitChanges struct {
	addedCount     int
	updatedCount   int
	unchangedCount int
	missingCodes   []string
}

func (foundChanges unitChanges) String() string {
	return fmt.Sprintf("%d added, %d updated, %d unchanged, %d missing from the list", foundChanges.addedCount, foundChanges.updatedCount, foundChanges.unchangedCount, len(foundChanges.missingCodes))
}
