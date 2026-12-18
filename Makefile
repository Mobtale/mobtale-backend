# Mobtale backend. Run `make help` to list targets.
SHELL := /bin/bash
-include .env
export

.PHONY: help setup db-up db-down db-reset run worker pilot test test-unit lint tidy build docker

help: ## List targets
	@grep -E '^[a-zA-Z_-]+:.*?## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*?## "}{printf "  %-12s %s\n", $$1, $$2}'

setup: ## First-time setup: copy .env, fetch modules, start the stack
	@test -f .env || cp .env.example .env
	go mod tidy
	$(MAKE) db-up

db-up: ## Start Postgres, Redis and MinIO in Docker
	docker compose up -d --wait

db-down: ## Stop the local stack (data is kept)
	docker compose down

db-reset: ## Stop the stack and delete all local data
	docker compose down -v

run: ## Run the API on your machine (uses .env)
	go run ./cmd/api

worker: ## Run the background worker (uses .env)
	go run ./cmd/worker

# Needs `make run` and `make worker` running with the same .env, and the
# MOBTALE_PILOT_* notes in .env.example followed.
pilot: ## Play one gig end to end against the running API and worker
	go run ./cmd/pilot

# -p 1: packages share one test database, and the ledger tests empty the
# ledger tables, so database tests run one package at a time.
test: ## Run all tests, including the database-backed ledger tests
	go test -race -count=1 -p 1 ./...

test-unit: ## Run only tests that need no database
	MOBTALE_TEST_DATABASE_URL= go test -race -count=1 ./...

lint: ## Vet and format check
	go vet ./...
	@test -z "$$(gofmt -l .)" || (echo "run gofmt on:"; gofmt -l .; exit 1)

tidy: ## Tidy go.mod and go.sum
	go mod tidy

build: ## Build both binaries into ./bin
	go build -o bin/api ./cmd/api
	go build -o bin/worker ./cmd/worker
	go build -o bin/pilot ./cmd/pilot

docker: ## Build the container image
	docker build -t mobtale-backend .
