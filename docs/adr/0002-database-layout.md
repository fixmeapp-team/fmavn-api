# 0002. One PostgreSQL database `fma_fixmeappvn`, one schema per module

- **Status**: Accepted
- **Date**: 2026-12-05
- **Tickets**: FMG-52, FMG-53

## Context

- Contracts ADR 0005 requires the `fma` prefix on every database name.
- The API is split into business-domain modules (ADR 0001). Each module should own its data, so modules can change their tables freely and one could later move to its own service.
- Laravel for Go connects through one `DATABASE_URL`; several databases would mean several connections and no transactions across them.
- The legacy system used seven separate databases (accounts, ecommerce, wallet, notifications, chat, CMS, geography), which made cross-area reporting and consistency hard (see `fmavn-contracts/docs/legacy-domain-inventory.md`).

## Options

1. **One database per module** (`fma_identity`, `fma_booking` …): strongest isolation; many connections, no cross-module transactions, more setup for every environment.
2. **One database, one PostgreSQL schema per module**: one connection; each module's tables live in its own schema, so ownership stays visible and enforceable; a module can still be moved to its own database later.
3. **One database, all tables in `public`**: simplest; nothing stops modules from reaching into each other's tables.

**Recommendation**: option 2.

## Decision

We will use **one PostgreSQL database named `fma_fixmeappvn`** (product owner, 2026-12-05).

Inside it, **each module owns one schema with the module's name** (`identity`, `customer`, `partner`, `catalog`, `booking`, `payment`, `wallet`, `promotion`, `messaging`, `notification`, `geo`, `admin`; `system` creates none until it needs tables):

- a module creates, changes and queries only the tables in its own schema;
- a module that needs another module's data calls that module's Go API, never its tables;
- migrations live in the owning module (`<module>/migrations/`) and create objects in that module's schema only;
- test databases follow the same name with a suffix: `fma_fixmeappvn_test`.

## Consequences

- One `DATABASE_URL` for every environment, matching how Laravel for Go connects.
- Cross-module reads go through Go code, which keeps the module boundary checkable (FMG-55); reporting that needs joins across modules is done through dedicated read models or exports, not ad-hoc joins.
- Docker Compose and the native setup create `fma_fixmeappvn` and its schemas the same way (FMG-57).
- Splitting a module into its own database later means moving one schema, not untangling shared tables. That split would be a new ADR and would follow the `fma_<name>` rule.
- The examples in contracts ADR 0005 (`fma_identity`, `fma_booking`) show the prefix rule, not a database-per-module requirement; this ADR applies that rule with a single database.
