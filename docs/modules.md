# Business modules

The API has one Go package per business domain, at the repository root ([ADR 0001](adr/0001-laravel-for-go.md)). A module owns everything about its domain: routes, handlers, rules, tables, jobs. The names are the same as in the contract ([`fmavn-contracts` ADR 0009](https://github.com/fixmeapp-team/fmavn-contracts/blob/main/docs/adr/0009-v1-scope.md)), so a word means the same thing in both repositories.

## Where does code go?

| Module | Holds |
|---|---|
| `system` | Health check, supported languages, which web addresses may call the API |
| `identity` | Accounts, phone OTP sign-in, access tokens |
| `customer` | Customer profiles and addresses |
| `partner` | Partner onboarding, documents, approval |
| `catalog` | Services on offer, prices, surcharges, add-ons |
| `booking` | Booking lifecycle (create, accept, start, complete, cancel) and dispatch to partners |
| `payment` | Invoices, payment methods, gateway callbacks |
| `wallet` | Partner wallets and their entries |
| `promotion` | Vouchers and their use |
| `messaging` | Chat between customer and partner on a booking |
| `notification` | Push, SMS and email delivery, in-app inbox |
| `geo` | Provinces and wards |
| `admin` | Back office: staff access, exports |

Put code in the module that owns the **data being changed**, not the one that asks for the change. Canceling a booking goes in `booking`, whoever cancels it; the refund it causes goes in `payment`.

Provinces and wards are official codes. A module that saves one checks it first with `geo.FindUnknownProvinces` or `geo.IsWardInProvince`.

A module that saves something for an account calls `identity.LockActiveAccount` first in its transaction. Limits per account then hold for requests that arrive together, and nothing is saved for an account that is just being deleted. It cleans up with a listener for `identity.AccountDeleted`, registered with `laravel.ListenAtDispatch` so that both happen or neither.

Code that belongs to no domain stays outside the modules: `support/` for shared technical code, and `commands/`, `jobs/`, `listeners/`, `routes/api.go` and `database/migrations/` for app-wide and framework items only.

## Shape of a module

Only `module.go` is required. Add the other files when the module needs them.

| Path | Holds |
|---|---|
| `<module>/module.go` | `<Name>Module` and its `Register` method: the one place that adds the module's parts to the app |
| `<module>/routes.go` | `registerRoutes`: the module's contract routes. `/v1` is added for you |
| `<module>/handlers*.go` | HTTP handlers: read input, call a rule, return a response |
| `<module>/models*.go` | Database models |
| `<module>/jobs*.go`, `listeners*.go`, `commands*.go` | Queued jobs, event listeners, console commands |
| `<module>/migrations/` | Migrations, listed in `migrations.All` |
| `<module>/*_test.go` | Tests of the module, in package `<module>_test`. `export_test.go` gives them the unexported names they need |

`Register` is the framework's package entry point (`laravel.Package`). Nothing is discovered automatically, so add each new part there:

```go
func (BookingModule) Register(appRegistrar *laravel.Registrar) error {
	appRegistrar.API(registerRoutes)
	appRegistrar.Migrations(migrations.All...)
	appRegistrar.Jobs(DispatchBooking{})
	appRegistrar.Listeners(laravel.Listen(releaseExpiredBooking))
	appRegistrar.Commands(&ExpireBookings{})

	return nil
}
```

A forgotten job fails with a clear error when it is dispatched. A forgotten **listener fails silently**: cover each listener with a test that dispatches its event.

Every route needs an access token. A handler reads the caller with `identity.GetCurrentAccount(webRequest)`. A route is open to everyone only when the contract says `security: []` and `identity/public_endpoints.go` lists it; a test compares the two and calls every other route without a token.

## Boundaries

- A module's public API is what its root package exports. Other modules call that, for example `booking.FindBooking(ctx, bookingId)`. Export only what others need.
- No code outside a module imports its sub-packages (`booking/migrations`, `booking/<anything>`). `tests/architecture` fails when that happens.
- A module never reads or writes another module's tables. No test checks this, so reviewers must.
- Go does not allow two modules to import each other. When both need to react to each other, one calls the other directly, and the other answers with an event that the first listens to.

## Add a module

The contract comes first: a new module starts in `fmavn-contracts`. Then, using `sample` as the name:

1. Create `sample/module.go`:

   ```go
   // Package sample provides ...
   package sample

   import laravel "go.laravel.com"

   // SampleModule plugs the sample module into the application (docs/modules.md).
   type SampleModule struct{}

   func (SampleModule) Register(appRegistrar *laravel.Registrar) error {
   	appRegistrar.API(registerRoutes)

   	return nil
   }
   ```

2. Create `sample/routes.go` (move handlers to `handlers.go` once there are several):

   ```go
   package sample

   import (
   	"go.laravel.com/config"
   	"go.laravel.com/routing"
   	"go.laravel.com/web"
   )

   func registerRoutes(apiRouter *routing.Router, appConfig *config.Config) {
   	apiRouter.Get("/samples", listSamples)
   }

   func listSamples(webRequest *web.Request) *web.Response {
   	return web.JSON(map[string]string{"status": "ok"})
   }
   ```

3. Import `app/sample` in `bootstrap/app.go` and add `sample.SampleModule{}` to `businessModules`.
4. Add the module's schema to `docker/postgres/create_module_schemas.sql`.
5. Add the module to the table above.
6. Run `go test ./tests/architecture` (every module folder is registered and has a schema) and `laravel route:list` (your routes appear under `/v1`).

## Add a table

Each module's tables live in the PostgreSQL schema with the module's name ([ADR 0002](adr/0002-database-layout.md)).

1. Write the migration in `<module>/migrations/`. `laravel make:migration` writes to `database/migrations/`, so move its file and its entry in `All` to the module.
2. Start the name with the UTC creation time (`2026_12_23_090000_create_bookings_table`). All modules' migrations run together in name order.
3. The module's first migration creates the schema: `create schema if not exists booking`. The setup script already did on your machine, but test databases and servers only run migrations.
4. Name tables with their schema: `schema.Create(ctx, "booking.bookings", ...)`.

> **`migrate:fresh` does not work with module tables.** It only drops tables in the `public` schema, so it then fails with `relation ... already exists`. (Test databases clean up on their own: `tests/test_database.go`.) To rebuild your local database, run `dropdb fma_fixmeappvn && make database` (native) or `make reset up` (Docker).

## Names

- Names in code follow the `naming-conventions` skill: two words or more, functions start with a verb (`BookingModule`, `cancelBooking`).
- Module names are the contract's single words. Framework names such as `Register` and `All` stay as they are.
- Paths and JSON fields follow the contract, never the names in code.
