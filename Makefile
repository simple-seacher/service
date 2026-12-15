.DEFAULT_GOAL := help

COMPOSE = docker compose --env-file .devcontainer/.env -f .devcontainer/compose.yaml
IN_CONTAINER ?= $(if $(or $(REMOTE_CONTAINERS),$(wildcard /.dockerenv /run/.containerenv)),1,0)

ifeq ($(IN_CONTAINER),0)
RUN_IN_WORKSPACE = $(COMPOSE) run --build --rm --no-deps -T workspace
endif

.PHONY: help up down restart logs build build-dev test coverage lint

help: ## Show available commands
	@awk 'BEGIN {FS = ":.*## "} /^[a-zA-Z0-9_-]+:.*## / {printf "%-16s %s\n", $$1, $$2}' $(firstword $(MAKEFILE_LIST))

up: ## Start the development workspace and PostgreSQL (host)
	$(COMPOSE) up -d

down: ## Stop the development stack (host)
	$(COMPOSE) down

restart: ## Restart the development containers (host)
	$(COMPOSE) restart

logs: ## Follow logs from the development stack (host)
	$(COMPOSE) logs -f

build: ## Build the searcher binary in bin/
	$(RUN_IN_WORKSPACE) go build -o bin/searcher ./cmd/searcher

build-dev: ## Build the development workspace image (host)
	$(COMPOSE) build workspace

test: ## Run all Go tests with the race detector
	$(RUN_IN_WORKSPACE) go test -race ./test/...

coverage: ## Run tests, write coverage.out, and print statement coverage
	$(RUN_IN_WORKSPACE) sh -ec 'go test -race -covermode=atomic -coverpkg=./cmd/...,./internal/... -coverprofile=coverage.out ./cmd/... ./internal/... ./test/... && go tool cover -func=coverage.out'

lint: ## Run golangci-lint
	$(RUN_IN_WORKSPACE) golangci-lint run ./...
