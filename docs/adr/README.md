# Architecture decision records (fmavn-api)

Decisions that only affect `fmavn-api`: framework, structure, database layout, internal tooling. Decisions that affect several repositories (API style, money, geography, brands …) live in [`fmavn-contracts/docs/adr/`](https://github.com/fixmeapp-team/fmavn-contracts/tree/main/docs/adr) and are not repeated here.

An ADR records one decision: the situation, the options, what was decided and what follows from it.

## How to add or change one

1. Copy [`0000-template.md`](0000-template.md) to the next free number: `NNNN-short-title.md`.
2. Fill every section. Use status **Proposed** while the decision is open; list the options and a recommendation.
3. Open a pull request. When it is agreed, set status **Accepted** and the date.
4. Never delete or rewrite an accepted ADR. To change it, write a new ADR and set the old one to **Superseded by NNNN**.
5. Add the ADR to the index below.

## Index

| # | Title | Status |
|---|---|---|
| [0001](0001-laravel-for-go.md) | Build the API on Laravel for Go | Accepted |
| [0002](0002-database-layout.md) | One PostgreSQL database `fma_fixmeappvn`, one schema per module | Accepted |
| [0003](0003-access-token-format.md) | Access tokens are ES256 JWTs, checked against the session on every request | Accepted |
