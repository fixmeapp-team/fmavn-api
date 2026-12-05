# 0001. Build the API on Laravel for Go

- **Status**: Accepted
- **Date**: 2026-12-05
- **Tickets**: FMG-52, FMG-53

## Context

`fmavn-api` implements the REST contract in `fmavn-contracts` (OpenAPI 3.1, ADR 0003 there) plus background jobs: OTP sending, dispatch of new bookings, reminders, payment callbacks, wallet entries, notifications (contracts ADR 0002 lists the jobs Hasura used to run). The team is small, so the framework should provide routing, validation, database access, migrations, queues, a scheduler and test helpers out of the box.

Earlier prototypes (Linear FMG-6 and FMG-19, canceled 2026-12-05) built the same foundation twice: plain Go with hand-picked libraries, and Laravel in PHP.

**Laravel for Go** (`github.com/laravel/go`, docs at `laravel.com/go/docs`) is an official Laravel framework written in Go:

- built on Go's standard `net/http`; the application is an `http.Handler`;
- routing, middleware, request validation, ORM, schema migrations (PostgreSQL by default; MySQL, MariaDB, SQLite available), queues and jobs, scheduler, events and listeners, mail, notifications, broadcasting, feature tests with a per-test database;
- `laravel new <app> --go` creates a project; `laravel dev` runs server and queue worker with rebuild on change; `go build` produces one binary;
- needs Go 1.27 or later; MIT licence;
- **beta**: published on the `0.x` branch, and "releases before 1.0 may include breaking changes to APIs and configuration";
- the starter is full-stack (Inertia, React, TypeScript, Tailwind, Vite, Node);
- nothing is discovered automatically: jobs, listeners, commands and migrations are listed in `bootstrap.Options`;
- no Docker tooling and no OpenAPI tooling of its own.

## Options

1. **Plain Go with libraries** (router, query builder, migration tool, job queue chosen separately): full control and stable dependencies; more glue code and decisions to make and maintain.
2. **Laravel (PHP)**: mature and stable, large ecosystem; a different runtime from the Go-based choice and higher memory per request than a Go binary.
3. **Laravel for Go**: Laravel's productivity (validation, ORM, migrations, queues, scheduler, testing) on a single Go binary; beta, with breaking changes possible before 1.0.

**Recommendation**: option 3, chosen by the product owner, with the safeguards below.

## Decision

We will build `fmavn-api` on **Laravel for Go**, used as an **API-only** service:

- the frontend parts of the starter (Inertia, React, Vite, Node) are removed; the API only serves JSON under `/v1`;
- the code is organized into **one Go package per business domain** at the repository root (`identity`, `catalog`, `booking` …), following the framework's own structure guide; each module registers its routes, migrations, jobs and listeners in `bootstrap` (FMG-55);
- the framework version is **pinned** in `go.mod`;
- Docker support (Dockerfile, Compose) is our own (FMG-57).

## Consequences

**Beta risk, and how we handle it:**

- Pin the exact framework version; upgrade on purpose, never implicitly.
- Upgrade routine: read the release notes, upgrade on a branch, run the full test suite and the contract tests, then merge. One upgrade per pull request.
- Keep business rules in plain Go types and functions inside each module; handlers, models and jobs call them. A breaking framework change then touches the edges, not the rules.
- Automated tests on every pull request (FMG-58) are the safety net for upgrades.
- If the framework stalls or breaks too often before 1.0, this ADR is superseded; the module structure and plain-Go business rules keep a move to option 1 contained.

**Other consequences:**

- One deployable binary plus one database; no PHP runtime and no Node in production.
- Tests and local development need PostgreSQL (the framework's test helpers use it), in Docker or installed natively.
- Every job, listener, command and migration must be registered by hand; a forgotten listener fails silently, so module registration is checked by a test (FMG-55).
- The framework's health route `/up` is replaced by the contract's `GET /v1/health` (FMG-56).
- OpenAPI is not generated from code: the contract in `fmavn-contracts` is the source of truth, and responses are tested against it.
