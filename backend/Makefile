SHELL := /bin/sh

APP_NAME := wms
GO_MAIN := ./cmd/api
MIGRATION_DIR := file://internal/database/migrations
MIGRATION_NAME ?=
DATABASE_URL ?=

ATLAS ?= atlas
SWAG ?= swag
GO ?= go
AIR ?= air

.PHONY: help makemigrations migrate swagger start air test

help:
	@printf '%s\n' \
		"Available targets:" \
		"  make makemigrations NAME=<migration_name>  Create a new Atlas SQL migration" \
		"  make migrate DATABASE_URL=<dsn>          Apply pending Atlas migrations" \
		"  make swagger                             Generate Swagger docs" \
		"  make start                               Run the backend API" \
		"  make air                                 Run air for development" \
		"  make test                                Run Go tests"

makemigrations:
	@if [ -z "$(MIGRATION_NAME)" ]; then \
		echo "MIGRATION_NAME is required, for example: make makemigrations MIGRATION_NAME=create_users"; \
		exit 1; \
	fi
	$(ATLAS) migrate new $(MIGRATION_NAME) --dir $(MIGRATION_DIR) --dir-format sql

migrate:
	@if [ -z "$(DATABASE_URL)" ]; then \
		echo "DATABASE_URL is required, for example: make migrate DATABASE_URL=postgres://user:pass@localhost:5432/db?sslmode=disable"; \
		exit 1; \
	fi
	$(ATLAS) migrate apply --dir $(MIGRATION_DIR) --url "$(DATABASE_URL)"

swagger:
	$(SWAG) init -g ./cmd/api/main.go -o ./docs --parseInternal --parseDependency

start:
	$(GO) run $(GO_MAIN)

air:
	$(AIR)

test:
	$(GO) test ./...