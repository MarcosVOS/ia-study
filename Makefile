# Shortcuts for the DEV environment. The commands are the ones in readme.md.

-include .env
export

.DEFAULT_GOAL := help
# The front-end's dev server port, fixed in web/vite.config.ts.
WEB_PORT := 5173

.PHONY: help env up down stop migrate migrate-down dev api worker web generate check-generated build test test-dev

help: ## List the targets
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  %-13s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

env: ## Create .env from .env.example if it does not exist
	@test -f .env || cp .env.example .env

up: env ## Start the dependencies and wait until they are healthy
	docker compose up -d --wait

down: ## Stop the dependencies, keeping their data
	docker compose down

stop: env ## Stop every compose service (all profiles, data is kept), then whatever still listens on the api, worker and front-end ports
	docker compose --profile '*' down
	@for port in $(lastword $(subst :, ,$(API_HTTP_ADDR))) $(lastword $(subst :, ,$(API_HEALTH_ADDR))) \
		$(lastword $(subst :, ,$(WORKER_HEALTH_ADDR))) $(WEB_PORT); do \
		for pid in $$(lsof -nP -t -iTCP:$$port -sTCP:LISTEN); do \
			name="$$(ps -o comm= -p $$pid)"; \
			case "$$name" in *docker*|*vpnkit*) echo "port $$port: skipping $$name (pid $$pid)"; continue;; esac; \
			echo "port $$port: stopping $${name##*/} (pid $$pid)"; \
			kill $$pid 2>/dev/null || true; \
		done; \
	done

migrate: env ## Apply the pending migrations
	go -C api tool goose -dir migrations postgres "$(DATABASE_URL)" up

migrate-down: env ## Undo the last migration
	go -C api tool goose -dir migrations postgres "$(DATABASE_URL)" down

dev: up ## Start the dependencies, apply the migrations, then the api, the worker and the front-end together (Ctrl-C stops all three)
	@$(MAKE) --no-print-directory migrate
	@$(MAKE) --no-print-directory -j3 api worker web

api: env ## Run the api
	go -C api run ./cmd/api

worker: env ## Run the worker
	go -C api run ./cmd/worker

web: ## Run the front-end dev server
	cd web && npm install && npm run dev -- --host

generate: ## Regenerate the Go server and the TypeScript types from openapi.yaml
	go -C api generate ./...
	cd web && npm run generate

check-generated: ## Fail if the generated code does not match openapi.yaml
	scripts/check-generated.sh

build: ## Build the Go executables and the front-end
	go -C api build ./...
	cd web && npm run build

test: ## Run the Go unit and integration tests (needs Docker)
	go -C api test ./...

test-dev: ## Run every DEV environment test (restarts the dependencies)
	@for t in $$(tests/dev/dev_env_test.sh 2>&1 | tail -n +2); do tests/dev/dev_env_test.sh $$t || exit 1; done
