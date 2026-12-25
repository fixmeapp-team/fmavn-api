package catalog

import (
	"context"

	"go.laravel.com/db"
)

// IsPropertyType reports whether there is a property type with this id. Use it
// before saving one in another module.
func IsPropertyType(ctx context.Context, propertyTypeId string) (bool, error) {
	return db.Table("catalog.property_types").WhereEq("id", propertyTypeId).Exists(ctx)
}
