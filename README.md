# fmavn-api

The FixMeApp REST API. It implements the contract in [`fmavn-contracts`](https://github.com/fixmeapp-team/fmavn-contracts) and runs the background jobs behind it.

> **Status:** foundation in progress (Linear epic FMG-52). The application code, the module layout, the health check, Docker and local setup are added by the next tickets.

## Decisions

- [ADR 0001](docs/adr/0001-laravel-for-go.md): built on **Laravel for Go** (beta `0.x`, version pinned), API-only, one module per business domain.
- [ADR 0002](docs/adr/0002-database-layout.md): one PostgreSQL database **`fma_fixmeappvn`**, one schema per module.
- [All decisions for this repository](docs/adr/README.md). Decisions that span repositories are in [`fmavn-contracts/docs/adr`](https://github.com/fixmeapp-team/fmavn-contracts/tree/main/docs/adr).
