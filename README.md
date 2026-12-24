# fmavn-api

The FixMeApp REST API. It implements the contract in [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) and runs the background jobs behind it.

Built on **Laravel for Go** `go.laravel.com v0.2.0` (pinned in `go.mod`; beta, see [ADR 0001](docs/adr/0001-laravel-for-go.md)). API-only: every route is under `/v1`, every response is JSON, and every error is `application/problem+json`.

> **Status:** foundation in progress (Linear epic FMA-52). Docker Compose is added by FMA-57.

## Requirements

- Go 1.27 or later
- PostgreSQL 16 or later, with a role that may create databases (tests create their own copies)
- Optional: the Laravel CLI for `laravel dev` (rebuild on change) and shorter commands

Install the Laravel CLI without touching your shell files:

```sh
curl -fsSL https://laravel.com/install.sh -o /tmp/laravel-install.sh   # read it first
LARAVEL_CLI_NO_MODIFY_PATH=1 LARAVEL_CLI_INSTALL_DIR="$HOME/.local" sh /tmp/laravel-install.sh
mv ~/.local/laravel ~/.local/bin/laravel   # if ~/.local/bin is on your PATH
```

Without the CLI, use `go run .` wherever the commands below say `laravel`.

## Run it on your machine

```sh
createdb fma_fixmeappvn              # one database, one schema per module (ADR 0002)
cp .env.example .env                 # adjust DATABASE_URL if you don't use the local socket
laravel key:generate                 # writes APP_KEY into .env
laravel migrate                      # framework tables (cache, jobs)
laravel dev                          # or: go run . serve --port 8080
```

Then `curl -i http://localhost:8080/v1/health` returns `200` with `{"status":"ok"}`, and any unknown path returns a `404` problem response. Logs are JSON lines on standard output; set `LOG_FORMAT=text` in `.env` for easier reading.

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

It also builds the Docker image once the repository has a `Dockerfile` (FMA-57). The Go version is set in the workflow; change it there and in `go.mod` together.

## Error responses

Every 4xx and 5xx response uses the contract's `ProblemDetails` shape:

```json
{"type":"/problems/not_found","title":"Not Found","status":404,"code":"not_found","detail":"Not Found"}
```

The `code` comes from the HTTP status (`not_found`, `validation_failed`, `rate_limited` …) unless a domain error sets its own with `GetProblemCode()`. Validation failures list each field in `errors` (see `support/apiproblems`).

## Decisions

- [ADR 0001](docs/adr/0001-laravel-for-go.md): built on Laravel for Go (beta, version pinned), API-only, one module per business domain.
- [ADR 0002](docs/adr/0002-database-layout.md): one PostgreSQL database `fma_fixmeappvn`, one schema per module.
- [All decisions for this repository](docs/adr/README.md). Decisions that span repositories are in [`fmavn-contracts/docs/adr`](https://github.com/fixmeapp-team/fmavn-contracts/tree/main/docs/adr).
