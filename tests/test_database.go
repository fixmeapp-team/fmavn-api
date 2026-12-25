package tests

import (
	"context"
	"testing"

	laravel "go.laravel.com"
	"go.laravel.com/db"
	"go.laravel.com/laraveltest"
)

// withCleanSchemas makes test databases survive a changed migration. The
// framework then rebuilds them, but it only drops the tables in "public" and
// leaves the module schemas (docs/modules.md). This migration runs first and
// drops the rest. It exists in test databases only.
var withCleanSchemas = laraveltest.OptionFunc(func(t testing.TB, appOptions *laravel.Options) {
	cleanupMigration := db.Migration{Name: "0000_00_00_000000_drop_module_schemas", Run: dropModuleSchemas}
	appOptions.Migrations = append([]db.Migration{cleanupMigration}, appOptions.Migrations...)
})

func dropModuleSchemas(ctx context.Context) error {
	_, err := db.Exec(ctx, `
		do $$
		declare schema_name text;
		begin
			for schema_name in
				select nspname from pg_namespace
				where nspname not in ('public', 'information_schema') and nspname not like 'pg\_%'
			loop
				execute format('drop schema %I cascade', schema_name);
			end loop;
		end $$`)

	return err
}
