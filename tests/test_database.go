package tests

import (
	"context"
	"fmt"
	"net/url"
	"testing"
	"time"

	laravel "go.laravel.com"
	"go.laravel.com/config"
	"go.laravel.com/db"
	"go.laravel.com/db/postgres"
	"go.laravel.com/laraveltest"

	"app/bootstrap"
)

// NewWithOwnDatabase builds the application with a database that only this test
// uses. Use it to send requests at the same time: New runs a whole test in one
// transaction, so its requests can never compete. It is slower, so use New for
// everything else.
func NewWithOwnDatabase(t testing.TB, with ...laraveltest.Option) *laraveltest.Client {
	t.Helper()

	databaseUrl, err := url.Parse(config.ReadTestingEnv(config.Root()).Require("DATABASE_URL"))
	if err != nil {
		t.Fatal("DATABASE_URL is not a valid URL")
	}
	serverDatabase, err := db.Open(db.Config{URL: databaseUrl.String()}, postgres.Driver)
	if err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() { _ = serverDatabase.Close() })

	databaseName := fmt.Sprintf("fma_fixmeappvn_test_own_%d", time.Now().UnixNano())
	if _, err := serverDatabase.Exec(t.Context(), "create database "+databaseName); err != nil {
		t.Fatal(err)
	}
	t.Cleanup(func() {
		if _, err := serverDatabase.Exec(context.Background(), "drop database "+databaseName+" with (force)"); err != nil {
			t.Error(err)
		}
	})

	databaseUrl.Path = "/" + databaseName
	ownDatabase := laraveltest.Env(map[string]string{"DATABASE_URL": databaseUrl.String()})
	client := laraveltest.New(t, bootstrap.Options(), append([]laraveltest.Option{testEnvironment, ownDatabase}, with...)...)
	client.Command("migrate --force").AssertSuccessful()

	return client
}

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
