-- One schema per module that owns tables (ADR 0002). Runs when the Docker
-- database is created, and from `make database` for a native one.
-- tests/architecture checks this list against the module folders.
create schema if not exists identity;
create schema if not exists customer;
create schema if not exists partner;
create schema if not exists catalog;
create schema if not exists booking;
create schema if not exists payment;
create schema if not exists wallet;
create schema if not exists promotion;
create schema if not exists messaging;
create schema if not exists notification;
create schema if not exists geo;
create schema if not exists admin;
