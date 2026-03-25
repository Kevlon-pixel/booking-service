COMPOSE ?= docker compose
DB_USER ?= postgres
DB_NAME ?= room_booking

.PHONY: help up down restart logs ps wait-db migrate seed test test-e2e load-test lint swagger

help:
	@echo "Available targets:"
	@echo "  make up       - build and start the full stack in background"
	@echo "  make down     - stop and remove the stack"
	@echo "  make restart  - restart the stack"
	@echo "  make logs     - follow compose logs"
	@echo "  make ps       - show compose services status"
	@echo "  make migrate  - run database migrations"
	@echo "  make seed     - reset and populate all tables with test data"
	@echo "  make test     - run Go tests"
	@echo "  make test-e2e - run end-to-end tests against BASE_URL"
	@echo "  make load-test - run Vegeta baseline + stress load tests"
	@echo "  make lint     - run golangci-lint"
	@echo "  make swagger  - regenerate Swagger docs"

up:
	$(COMPOSE) up --build -d

down:
	$(COMPOSE) down --remove-orphans

restart: down up

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

wait-db:
	$(COMPOSE) up -d db
	$(COMPOSE) exec -T db sh -c "until pg_isready -U $(DB_USER) -d $(DB_NAME); do sleep 1; done"

migrate:
	$(MAKE) wait-db
	$(COMPOSE) run --rm migrate

seed: migrate
	$(COMPOSE) --profile manual run --rm seed

test:
	go test ./...

test-e2e:
	go test -tags=e2e ./test/e2e/...

load-test:
	go run ./test/load

lint:
	golangci-lint run

swagger:
	swag init -g cmd/server/main.go -o docs
