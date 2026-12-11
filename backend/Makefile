.DEFAULT_GOAL := help

COMPOSE := docker compose

SERVICES := auth match chat profile event notification moderation

API_DIR := api

SERVICE ?= auth
NAME ?= migration


# Load database credentials
-include .env

SERVICE_UPPER := $(shell echo "$(SERVICE)" | tr '[:lower:]' '[:upper:]')

# Goose configuration
GOOSE = $(COMPOSE) run --rm \
	-e PGUSER=$(SERVICE)_user \
	-e PGDATABASE=$(SERVICE)_db \
	-e PGPASSWORD \
	goose -dir /migrations/$(SERVICE)

.PHONY: help pull infra-up up down logs \
	migrate-up migrate-down migrate-status \
	migrate-create migrate-all check-service check-password \
	proto-gen proto-lint proto-format proto-build proto-deps \
	fmt fmt-check vet test build \
	proto-lint proto-build check-go check-proto check
        

help:
	@echo "make infra-up"
	@echo "make up"
	@echo "make down"
	@echo "make logs"
	@echo "make migrate-up SERVICE=auth"
	@echo "make migrate-down SERVICE=auth"
	@echo "make migrate-status SERVICE=auth"
	@echo "make migrate-create SERVICE=auth NAME=create_users"
	@echo "make migrate-all"
	@echo "make proto-gen"
	@echo "make proto-lint"
	@echo "make proto-format"
	@echo "make proto-build"
	@echo "make proto-deps"

check-service:
	@case "$(SERVICE)" in \
		$(subst $(space),|,$(strip $(SERVICES)))) ;; \
		*) echo "Unknown service: $(SERVICE)"; exit 1 ;; \
	esac

empty :=
space := $(empty) $(empty)

check-password:
	@test -n "$$PGPASSWORD" || \
		{ echo "Database password is missing"; exit 1; }

# Export only the selected database password
migrate-up migrate-down migrate-status: export PGPASSWORD = $($(SERVICE_UPPER)_DB_PASSWORD)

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

# Code quality

fmt:
	go fmt ./...

fmt-check:
	@files="$$(gofmt -l .)" || exit 1; \
	if [ -n "$$files" ]; then \
		echo "Unformatted Go files:"; \
		echo "$$files"; \
		exit 1; \
	fi

vet:
	go vet ./...

test:
	go test -race -count=1 ./...

build:
	go build ./...


# CI checks

check-go: fmt-check vet test build

check-proto: proto-lint proto-build

check: check-go check-proto
