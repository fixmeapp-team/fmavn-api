# fmavn-api: Laravel for Go, API-only

The FixMeApp REST API, built on Laravel for Go (`go.laravel.com`, version pinned in `go.mod`). It serves JSON only: no web routes, sessions, views, Inertia or frontend toolchain (ADR 0001). The framework's bundled skills under `.agents/skills/` were written for full-stack apps; ignore their Inertia, view, session and form-redirect parts.

## Sources of truth

- **API contract**: `fmavn-contracts` (`dist/openapi.yaml`). Paths, fields, status codes and error codes come from the contract; never invent an endpoint that is not in it.
- **Decisions**: `docs/adr/` here (framework, database layout) and `fmavn-contracts/docs/adr/` (decisions that span repositories).
- **Naming**: `.claude/skills/naming-conventions` for names in code; names on the wire follow the contract. Names fixed by the framework (`Options`, `All`, `Schedule`, `Index`/`Show`/`Store` handlers) or by the contract are exceptions.

## Project layout

- `main.go`, `bootstrap/app.go`: application options; routes are mounted under `/v1` (`APIPrefix`).
- `<module>/` (`identity`, `catalog`, `booking` …): one package per business domain, holding its routes, handlers, models, jobs and migrations. Read `docs/modules.md` before adding code to a module or adding a module.
- `routes/api.go`: routes that belong to no module; contract routes go in their module.
- `support/apiproblems/`: turns every error response into RFC 9457 problem details (`application/problem+json`) with a stable `code`. For a code of the contract, return `apiproblems.NewCodedProblem(status, code, detail)`; for a 422 that names fields, `apiproblems.NewFieldProblems`.
- `catalog.CalculatePrice`: the only place that calculates the price of a service. Never use a price sent by an app.
- `support/listpages/`: `limit`, `cursor` and `q` of every list endpoint, and the contract's ListPage answer. Order by columns that are unique together.
- `support/requestlimits/`: add `requestlimits.PublicReadLimit{}` to every public route that reads data.
- `database/migrations/`: framework tables (cache, jobs). Business modules keep their own migrations in `<module>/migrations/`, in their own PostgreSQL schema (ADR 0002).
- `Dockerfile`, `compose.yaml`, `Makefile`, `docker/`: Docker and native setup (README). The `dev` stage is for Compose, the `release` stage is what gets deployed.
- `commands/`, `jobs/`, `listeners/`, `services/`: app-wide registries the framework reads. Nothing is discovered automatically: a module registers its commands, jobs and listeners in its `module.go`.
- `tests/`: `tests.New(t)` builds the app with its own test database copy. `tests/architecture/` checks module registration and boundaries. `tests/contract/` checks a response body against a schema of the pinned contract: call `contract.AssertMatchesSchema` in the feature test of every endpoint.

## Commands

- Run the API and PostgreSQL in Docker: `make up` (rebuilds on change); `make help` lists the rest
- Run the API natively: `make database` once, then `make dev` (rebuilds on change)
- Run migrations: `make migrate` (Docker) or `go run . migrate` (native)
- Tests: `go test ./...` (needs PostgreSQL; see README)
- Vet: `go vet ./...` — Format: `gofmt -w .`
- Check the framework docs for the installed version: `.agents/skills/writing-laravel-go-apps/scripts/docs-path.sh`

## Conventions

- Read the installed framework docs before using a framework API; never guess from Laravel PHP or other Go frameworks.
- Never import another module's sub-packages or query its tables; call its exported Go API (`docs/modules.md`).
- Keep handlers thin; put business rules in plain Go functions inside their module so framework upgrades touch the edges only (ADR 0001).
- Every route needs an access token unless `identity/public_endpoints.go` lists it, which must match the contract's `security: []`. Read the caller with `identity.GetCurrentAccount(webRequest)`.
- Every error response is problem+json; do not write JSON error bodies by hand.
- Write HTTP feature tests through `tests.New(t)` and unit tests next to plain functions; do not test framework behaviour itself.
