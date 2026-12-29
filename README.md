# fmavn-api

The FixMeApp REST API. It implements the contract in [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) and runs the background jobs behind it.

Built on **Laravel for Go** `go.laravel.com v0.2.0` (pinned in `go.mod`; beta, see [ADR 0001](docs/adr/0001-laravel-for-go.md)). API-only: every route is under `/v1`, every response is JSON, and every error is `application/problem+json`.

> **Status:** foundation in progress (Linear epic FMA-52).

## Run it

Both ways serve the same API on <http://localhost:8080> and rebuild it when you save a file. Pick one; switching needs no code change. `make help` lists every command.

| | Docker | Native |
|---|---|---|
| Needs | Docker with Compose 2.24 or later | Go 1.27 or later, PostgreSQL 16 or later |
| Good for | a clean setup that is the same for everyone | the fastest feedback, a debugger |
| Database | PostgreSQL 18 in a container, port 5433 on your machine | your own PostgreSQL |

### With Docker

```sh
make up                                     # build, start, wait until healthy
curl -i http://localhost:8080/v1/health     # 200 {"status":"ok"}
```

The first `make up` downloads images and compiles, which takes a few minutes. After that it takes seconds. It creates the database, one schema per module ([ADR 0002](docs/adr/0002-database-layout.md)) and all tables, and loads the provinces and wards.

| Command | Does |
|---|---|
| `make logs` | follow the logs of the API and the database |
| `make migrate` | run new migrations and load the provinces and wards (`make up` does this too) |
| `make down` | stop, keep the data |
| `make reset` | stop and **delete the data** |

`docker compose version` must work. Docker Desktop includes Compose; on Linux, install the `docker-compose-plugin` package from [Docker's own repository](https://docs.docker.com/compose/install/linux/).

### Native

Your PostgreSQL role must be allowed to create databases (tests create their own copies).

```sh
cp .env.example .env      # adjust DATABASE_URL if you don't use the local socket
go run . key:generate     # writes APP_KEY into .env
go run . access-token:key >> .env   # the key that signs access tokens
make database             # once: database, tables, provinces and wards
make dev                  # run, rebuild on change
make worker               # in a second terminal: run queued jobs, such as sending SMS
```

`make database` uses `createdb` and `psql`, which follow `PGHOST`, `PGUSER` and `PGPASSWORD`. You can also run natively against the database in Docker: `docker compose up --detach --wait postgres`, use the second `DATABASE_URL` in `.env.example`, then `go run . migrate` and `go run . geo:load` in place of `make database`.

The Laravel CLI is optional. With it, `laravel dev` also runs a queue worker.

Logs are JSON lines on standard output; set `LOG_FORMAT=text` in `.env` for easier reading.

### Common problems

| Problem | Fix |
|---|---|
| `port is already allocated` or `address already in use` on 8080 | Set another `SERVER_PORT` in `.env`; both ways use it |
| The same on 5433 | Set another `POSTGRES_PORT` in `.env` |
| `ACCESS_TOKEN_KEY is not set` | Outside `APP_ENV=local` the API needs a key: see [Access tokens](#access-tokens). If you run it on your machine, `.env` is missing |
| `docker: 'compose' is not a docker command` | Install the Compose plugin, see above |
| A web app says it cannot connect, but `curl` works | Add its address to `WEB_ORIGINS` in `.env` and restart |
| `connection refused` or no such socket, native | PostgreSQL is not running, or its socket is elsewhere (`/tmp` with Homebrew): change `host=` in `DATABASE_URL` |
| `database "fma_fixmeappvn" already exists` from `make database` | It was created before; run `go run . migrate` and `go run . geo:load` |
| `GET /v1/provinces` returns an empty list | The list is not loaded: `make migrate` (Docker) or `go run . geo:load` (native) |
| A new module's schema is missing in Docker | The schema script only runs on an empty database: `make reset up` |
| No SMS in the log | No worker is running (`make worker`), or `LOG_LEVEL` is without `sms=debug` |
| `make up` fails | `make logs` shows the compile error or the failed migration |

### Release image

`docker build -t fmavn-api .` builds the image to deploy: one binary, no Go toolchain, not root, with a health check on `/v1/health`. Run the same image a second time with the command `queue:work` (and without its health check): that worker sends the SMS. Run it a third time with `schedule:work`: that scheduler starts the daily clean-ups, and every minute cancels bookings that found no partner (`schedule:list` shows them, times are UTC). The API needs `APP_KEY`, `APP_URL`, `DATABASE_URL` and `ACCESS_TOKEN_KEY`, and does not start without the last one. Behind a load balancer, set `TRUSTED_PROXIES` too. Set `WEB_ORIGINS` to the addresses of the web apps, or browsers cannot use the API. It does not run migrations on its own: run it once with `migrate --force` and once with `geo:load` before each deploy.

## Modules

The code is split into one package per business domain (`identity`, `catalog`, `booking` …). [docs/modules.md](docs/modules.md) says where code goes, how to add a module and what modules may import from each other.

## Tests

```sh
go test ./...
```

Tests never touch `fma_fixmeappvn`: each test package uses a numbered copy (`fma_fixmeappvn_test_1`, …) that the framework creates from `DATABASE_URL`.

Contract tests check responses against a pinned copy of the contract; [tests/contract/testdata/README.md](tests/contract/testdata/README.md) says which commit and how to update it.

## Checks on every pull request

The GitHub Actions workflow [`api-checks`](.github/workflows/api-checks.yml) runs on every pull request and on `main`. Run the same checks before you push:

```sh
gofmt -l .                      # prints nothing when every file is formatted
go vet ./...
go build ./...
go test ./tests/architecture    # module registration and boundaries
go test ./...
```

It also builds the release image, and a second job, `docker-checks`, starts the Compose setup, checks the health endpoint and starts it again from empty volumes.

The Go version is set in the workflow, in `Dockerfile` and in `go.mod`; change them together.

## Access tokens

Every endpoint needs a valid access token (`Authorization: Bearer …`), except the public ones in `identity/public_endpoints.go`. A new endpoint is protected without doing anything; its handler reads the caller with `identity.GetCurrentAccount`.

Tokens are signed with `ACCESS_TOKEN_KEY`. On your machine it is optional: without it, the API makes a temporary key at every start, and access tokens from before the restart stop working. To keep them, add a key to `.env`; Docker reads it too:

```sh
go run . access-token:key >> .env
# without Go on your machine:
docker compose run --rm --no-deps migrate go run . access-token:key >> .env
```

For servers, print one with `APP_ENV=local go run . access-token:key`, use a different key in every environment, and keep it in the platform's secret store. [ADR 0003](docs/adr/0003-access-token-format.md) explains the format and how to replace a key.

A session lasts 30 days after its last refresh. A refresh token works once; using it again ends the session and logs the warning `refresh token used again, session ended`. A small `seconds_since_first_use` there means that the app probably never got the answer to its last refresh.

## Sign-in codes

A person signs in with a phone number and a 6-digit code by SMS (`POST /v1/auth/otp`, then `/v1/auth/otp/verify`).

| `APP_ENV` | How the person gets the code |
|---|---|
| `local`, `development`, `testing` | The answer to `POST /v1/auth/otp` holds it as `test_code`, and the apps show it next to the code field. With `sms=debug` in `LOG_LEVEL`, the SMS text is also in the worker's log |
| `staging`, `production` and every other value | Real SMS only. This needs an SMS provider |

Anyone who can reach an environment that returns codes can sign in with any phone number, so keep real customer data out of it.

```sh
curl -X POST http://localhost:8080/v1/auth/otp --json '{"phone_number":"+84901234567","app":"customer"}'
curl -X POST http://localhost:8080/v1/auth/otp/verify --json '{"phone_number":"+84901234567","app":"customer","code":"<test_code>"}'
```

The limits per phone number come from the contract. The limits per IP address and in total are in `.env.example`; reaching one logs the warning `sign-in limit reached`.

`OTP_TEST_NUMBERS` gives app-store reviewers a number with a fixed code. Whoever knows the pair can sign in, so set it only while a review runs and never use a real person's number. Every use is logged as a warning.

## Deleted accounts

`DELETE /v1/me` signs the person out everywhere at once and dispatches `identity.AccountDeleted`. A daily task empties the account's personal data after 7 days; its row and id stay. The contract promises 30 days at most: the warning `personal data of deleted accounts is kept longer than 30 days` means that the task keeps failing or the scheduler is not running.

## Provinces and wards

`GET /v1/provinces` and `GET /v1/provinces/{province_code}/wards` serve the list in [`geo/data`](geo/data/README.md), which says where it comes from and how to update it. `geo:load` writes it to the database: it adds and corrects units, never deletes one, and can run again at any time.

Other modules save codes only. They check them with `geo.FindUnknownProvinces` and `geo.IsWardInProvince`, and read the names with `geo.FindWardNames`.

Lists that anyone can read allow 600 requests per minute from one IP address, all lists together (`support/requestlimits`).

## Service catalog

`GET /v1/services` and `GET /v1/services/{service_id}` serve what staff made visible. Services, options and add-ons are hidden (`is_visible`), never deleted, because bookings refer to them.

`POST /v1/services/{service_id}/price` calculates the full price. `catalog.CalculatePrice` is the only place that does, and booking calls it too. Work must start and end within the hours of its service (`earliest_start_time`, `latest_end_time`), 07:00 to 22:00 unless the row says otherwise. A surcharge is a row of `catalog.surcharges`; every one that fits the start time is added.

A new database has no services. For development, load a few invented ones; the command refuses to run on staging and production:

```sh
go run . catalog:load-examples                                   # native
docker compose run --rm migrate go run . catalog:load-examples   # Docker
```

## Customer addresses

`/v1/me/addresses` holds the places a person saved, at most 20 (`customer.MAXIMUM_ADDRESSES`). Every query starts from the account, so an address of somebody else is `404`. Other modules read one with `customer.FindAddress` and keep their own copy. Deleting the account deletes its addresses in the same transaction.

The map point is checked roughly (`geo.IsPointInVietnam`): swapped and faraway points are refused, places just across the border are not.

## Bookings

`POST /v1/bookings` saves a booking with its own copy of names, address and price, so later changes elsewhere do not change it. Everything happens in one transaction (`booking/create_booking.go`):

- **Price:** always from `catalog.CalculatePrice`. The `expected_total` of the app is only compared; a difference is `409 price_changed` with the new price.
- **Booking once:** the `Idempotency-Key` is kept for 24 hours per customer. The same request again returns the first booking.
- **Number:** `FMA-2612-0042` is year, month and a counter that starts again each Vietnamese month (`booking.number_counters`).
- **Limits:** at most 10 open bookings per customer, and only cash for now.

`changeStatus` (`booking/status_changes.go`) is the only way to change a status. It locks the booking, checks that the change is allowed, writes the history (`booking.status_changes`) and dispatches `booking.BookingStatusChanged`. A new kind of change is a new `statusAction` there. Customers can cancel only while the status is `new`.

A booking that is still `new` at its start time is canceled by the system, usually within a minute (`booking/missed_starts.go`). This needs the scheduler: without `schedule:work` such bookings stay open. After a pause the next run cancels all of them.

When an account is deleted, its open bookings are canceled at once. Seven days later a nightly task removes name, phone number, street, notes, map point and the customer's cancel reason from all its bookings.

`booking.BookingCreated` is dispatched after saving. No partner can take a booking yet, so do not open this to real customers.

## Web apps

A browser lets a web page read our answers only when the API allows the address of that page (CORS). `WEB_ORIGINS` lists these addresses, exactly as the browser shows them: scheme, host and port. Without it, no web page can call the API; phones and servers always can. The API does not start with a `*` or a path in the list.

The web apps send no cookies: tokens travel in the `Authorization` header and the JSON body ([`fmavn-contracts` ADR 0014](https://github.com/fixmeapp-team/fmavn-contracts/tree/main/docs/adr)).

## Error responses

Every 4xx and 5xx response uses the contract's `ProblemDetails` shape:

```json
{"type":"/problems/not_found","title":"Not Found","status":404,"code":"not_found","detail":"Not Found"}
```

The `code` comes from the HTTP status (`not_found`, `validation_failed`, `rate_limited` …) unless a domain error sets its own with `apiproblems.NewCodedProblem`. An error with a `GetProblemMembers` method adds fields of its own. Validation failures list each field in `errors` (see `support/apiproblems`).

## Decisions

- [ADR 0001](docs/adr/0001-laravel-for-go.md): built on Laravel for Go (beta, version pinned), API-only, one module per business domain.
- [ADR 0002](docs/adr/0002-database-layout.md): one PostgreSQL database `fma_fixmeappvn`, one schema per module.
- [ADR 0003](docs/adr/0003-access-token-format.md): access tokens are ES256 JWTs, and the session is read on every request.
- [All decisions for this repository](docs/adr/README.md). Decisions that span repositories are in [`fmavn-contracts/docs/adr`](https://github.com/fixmeapp-team/fmavn-contracts/tree/main/docs/adr).
