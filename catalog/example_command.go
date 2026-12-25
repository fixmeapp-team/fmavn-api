package catalog

import (
	"context"
	_ "embed"
	"errors"
	"fmt"
	"slices"

	"go.laravel.com/config"
	"go.laravel.com/console"
	"go.laravel.com/db"

	"app/geo"
)

const EXAMPLE_COMMAND_NAME = "catalog:load-examples"

//go:embed example_catalog.sql
var exampleCatalogSql string

// exampleProvinces are the provinces in example_catalog.sql.
var exampleProvinces = []string{"01", "79"}

// loadExampleCatalog fills an empty catalog, so that developers of the API and
// the apps see services. The real ones come from staff.
type loadExampleCatalog struct {
	appEnvironment config.Environment
}

func (loadExampleCatalog) Name() string { return EXAMPLE_COMMAND_NAME }
func (loadExampleCatalog) Description() string {
	return "Load invented services for development; refused on staging and production"
}

func (exampleCommand loadExampleCatalog) Run(ctx context.Context, commandConsole *console.Console) error {
	if !slices.Contains([]config.Environment{config.Local, config.Testing, "development"}, exampleCommand.appEnvironment) {
		return fmt.Errorf("customers could book the invented services: %s does not run with APP_ENV=%s", EXAMPLE_COMMAND_NAME, exampleCommand.appEnvironment)
	}
	unknownProvinces, err := geo.FindUnknownProvinces(ctx, exampleProvinces)
	if err != nil {
		return err
	}
	if len(unknownProvinces) > 0 {
		return errors.New("the provinces are missing: run geo:load first")
	}
	if err := db.Transaction(ctx, func(ctx context.Context) error {
		_, err := db.Exec(ctx, exampleCatalogSql)

		return err
	}); err != nil {
		return err
	}
	commandConsole.Success("The example services are in the catalog.")

	return nil
}
