# Run "make" to list every command. Ports can be changed per run, for
# example "make dev WEB_PORT=9000".

WEB_PORT        ?= 7340
API_PORT        ?= 7341
DOCKER_WEB_PORT ?= 7342
DOCKER_API_PORT ?= 7343
export WEB_PORT API_PORT DOCKER_WEB_PORT DOCKER_API_PORT

.DEFAULT_GOAL := help
.PHONY: help install dev docker kill check coverage production

help: ## List every command
	@echo "Usage: make <command>"
	@echo
	@awk 'BEGIN {FS = ":.*## "} /^[a-z-]+:.*## / {printf "  make %-12s %s\n", $$1, $$2}' $(MAKEFILE_LIST)

install: ## Download every dependency of the API and the web app
	@command -v go >/dev/null 2>&1 || { echo "Go 1.27 or newer is required. See https://go.dev/dl"; exit 1; }
	@command -v npm >/dev/null 2>&1 || { echo "Node.js 22.12 or newer is required. See https://nodejs.org"; exit 1; }
	cd apps/api-calculator && go mod download
	cd apps/web-calculator && npm ci

dev: ## Start or restart the API and the web app locally, with hot reload
	@./scripts/dev.sh

docker: ## Rebuild both images and start or restart the services in Docker
	@./scripts/docker.sh

kill: ## Stop everything started by make dev and make docker
	@./scripts/kill.sh

check: ## Run formatting, lint, type checks, tests and builds of both apps
	@./scripts/check.sh

coverage: ## Generate the HTML coverage reports of both apps
	@./scripts/coverage.sh

production: ## Release dev to main after every check. Run by a person, never by an AI agent
	@./scripts/production.sh
