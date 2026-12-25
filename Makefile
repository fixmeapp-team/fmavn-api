.DEFAULT_GOAL := help
.PHONY: help up down reset logs migrate database dev worker test

DATABASE_NAME := fma_fixmeappvn
AIR_VERSION := v1.68.0

help: ## List the commands
	@awk -F ':.*## ' '/^[a-z]+:.*## / { printf "make %-10s %s\n", $$1, $$2 }' $(MAKEFILE_LIST)

up: ## Docker: start the API and PostgreSQL, wait until healthy
	docker compose up --detach --build --wait

down: ## Docker: stop everything, keep the data
	docker compose down

reset: ## Docker: stop everything and delete the data
	docker compose down --volumes

logs: ## Docker: follow the logs
	docker compose logs --follow

migrate: ## Docker: run new migrations, load provinces and wards
	docker compose run --rm migrate

database: ## Native: create the database and its tables, load provinces and wards
	createdb $(DATABASE_NAME)
	psql --quiet --set ON_ERROR_STOP=1 --dbname $(DATABASE_NAME) --file docker/postgres/create_module_schemas.sql
	go run . migrate
	go run . geo:load

dev: ## Native: run the API, rebuild on change
	go run github.com/air-verse/air@$(AIR_VERSION) -c .air.server.toml

worker: ## Native: run queued jobs, such as sending SMS
	go run . queue:work

test: ## Run all tests (needs a PostgreSQL in DATABASE_URL)
	go test ./...
