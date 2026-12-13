
.DEFAULT_GOAL := help

# Go workspace configuration
GO_MODULES := $(patsubst %/go.mod,%,$(wildcard api/go.mod pkg/go.mod services/*/go.mod))

# Docker Compose configuration
COMPOSE := docker compose

SERVICES := auth match chat profile event notification moderation
APP_SERVICES := api-gateway $(SERVICES)

API_DIR := api

SERVICE ?= auth
NAME ?= migration

# Load database credentials
-include .env

SERVICE_UPPER := $(shell echo "$(SERVICE)" | tr '[:lower:]' '[:upper:]')

empty :=
space := $(empty) $(empty)

# Goose configuration
GOOSE = $(COMPOSE) run --rm \
	-e PGUSER=$(SERVICE)_user \
	-e PGDATABASE=$(SERVICE)_db \
	-e PGPASSWORD \
	goose -dir /migrations/$(SERVICE)

# Export only the selected database password
migrate-up migrate-down migrate-status: export PGPASSWORD = $($(SERVICE_UPPER)_DB_PASSWORD)

.PHONY: help \
	pull infra-up up down logs ps \
	up-service build-service stop-service restart-service logs-service \
	check-service check-app-service check-password \
	migrate-up migrate-down migrate-status migrate-create migrate-all usersloadsim \
	proto-gen proto-lint proto-format proto-build proto-deps \
	deps tidy sync fmt fmt-check vet test build \
	check-go check-proto check

# Help

help:
	@echo ""
	@echo "Infrastructure:"
	@echo "  make pull"
	@echo "  make infra-up"
	@echo "  make up"
	@echo "  make down"
	@echo "  make logs"
	@echo "  make ps"
	@echo ""
	@echo "Service management:"
	@echo "  make up-service SERVICE=auth"
	@echo "  make build-service SERVICE=auth"
	@echo "  make stop-service SERVICE=auth"
	@echo "  make restart-service SERVICE=auth"
	@echo "  make logs-service SERVICE=auth"
	@echo ""
	@echo "Database migrations:"
	@echo "  make migrate-up SERVICE=auth"
	@echo "  make migrate-down SERVICE=auth"
	@echo "  make migrate-status SERVICE=auth"
	@echo "  make migrate-create SERVICE=auth NAME=create_users"
	@echo "  make migrate-all"
	@echo "  make usersloadsim"
	@echo ""
	@echo "Protocol Buffers:"
	@echo "  make proto-gen"
	@echo "  make proto-lint"
	@echo "  make proto-format"
	@echo "  make proto-build"
	@echo "  make proto-deps"
	@echo ""
	@echo "Go workspace:"
	@echo "  make deps"
	@echo "  make tidy"
	@echo "  make sync"
	@echo ""
	@echo "Code quality:"
	@echo "  make fmt"
	@echo "  make fmt-check"
	@echo "  make vet"
	@echo "  make test"
	@echo "  make build"
	@echo "  make check"
	@echo ""

# Validation

check-service:
	@case "$(SERVICE)" in \
		$(subst $(space),|,$(strip $(SERVICES)))) ;; \
		*) echo "Unknown database service: $(SERVICE)"; exit 1 ;; \
	esac

check-app-service:
	@case "$(SERVICE)" in \
		$(subst $(space),|,$(strip $(APP_SERVICES)))) ;; \
		*) echo "Unknown application service: $(SERVICE)"; exit 1 ;; \
	esac

check-password:
	@test -n "$$PGPASSWORD" || \
		{ echo "Database password is missing"; exit 1; }

# Infrastructure

pull:
	$(COMPOSE) pull

infra-up:
	$(COMPOSE) up -d --wait postgres auth-redis

up: infra-up
	$(MAKE) migrate-all
	$(COMPOSE) up -d --build

down:
	$(COMPOSE) down

logs:
	$(COMPOSE) logs -f

ps:
	$(COMPOSE) ps

# Service management

up-service: check-app-service
	@if [ "$(SERVICE)" != "api-gateway" ]; then \
		$(MAKE) infra-up && \
		$(MAKE) migrate-up SERVICE=$(SERVICE) || exit 1; \
	fi
	$(COMPOSE) up -d --build --no-deps $(SERVICE)

build-service: check-app-service
	$(COMPOSE) build $(SERVICE)

stop-service: check-app-service
	$(COMPOSE) stop $(SERVICE)

restart-service: check-app-service
	$(COMPOSE) restart $(SERVICE)

logs-service: check-app-service
	$(COMPOSE) logs -f $(SERVICE)

# Database migrations

migrate-up: check-service check-password
	$(GOOSE) up

migrate-down: check-service check-password
	$(GOOSE) down

migrate-status: check-service check-password
	$(GOOSE) status

migrate-create: check-service
	$(COMPOSE) run --rm --no-deps \
		--user "$$(id -u):$$(id -g)" \
		goose \
		-dir /migrations/$(SERVICE) create $(NAME) sql

migrate-all:
	@set -e; \
	for service in $(SERVICES); do \
		$(MAKE) migrate-up SERVICE=$$service; \
	done

usersloadsim: export AUTH_DB_PASSWORD := $(AUTH_DB_PASSWORD)
usersloadsim: export PROFILE_DB_PASSWORD := $(PROFILE_DB_PASSWORD)
usersloadsim:
	@python3 infrastructure/usersloadsim/load.py

# Protocol Buffers

proto-gen:
	cd $(API_DIR) && buf generate

proto-lint:
	cd $(API_DIR) && buf lint

proto-format:
	cd $(API_DIR) && buf format -w

proto-build:
	cd $(API_DIR) && buf build

proto-deps:
	cd $(API_DIR) && buf dep update

# Go workspace

define run-go
	@set -e; \
	for module in $(GO_MODULES); do \
		echo "=== $(1): $$module ==="; \
		(cd "$$module" && GOWORK=off $(1)); \
	done
endef

deps:
	$(call run-go,go mod download)

tidy:
	$(call run-go,go mod tidy)

sync:
	go work sync

# Code quality

fmt:
	$(call run-go,go fmt ./...)

fmt-check:
	@files="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$files" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet:
	$(call run-go,go vet ./...)

test:
	$(call run-go,go test -race -count=1 ./...)

build:
	$(call run-go,go build ./...)

# CI checks

check-go: fmt-check vet test build

check-proto: proto-lint proto-build

check: check-go check-proto
