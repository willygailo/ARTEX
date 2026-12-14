# ARTEX Docker Development & Build Makefile

COMPOSE_DEV := docker compose -f docker-compose.dev.yml

.PHONY: help init build-sandbox dev dev-lab dev-ollama down logs test test-go test-web build verify-llm

help:
	@echo "ARTEX Docker Development Commands:"
	@echo "  make init          - Generate .env secrets and prepare ./data directories"
	@echo "  make build-sandbox - Build the Polyglot Sandbox image (Python/TS/Node/Ruby/PHP/Lua/Playwright)"
	@echo "  make dev           - Start full-stack hot-reload dev environment (UI :5173, API :8787)"
	@echo "  make dev-lab       - Start dev environment + local OWASP Juice Shop target (:3000)"
	@echo "  make dev-ollama    - Start dev environment + local Ollama LLM + Juice Shop lab"
	@echo "  make verify-llm    - Run strict live tool-calling check against active LLM profile"
	@echo "  make test          - Run Go backend and Next.js frontend test suites in Docker"
	@echo "  make build         - Build self-contained production Docker image (artex:local)"
	@echo "  make logs          - Tail live logs from Go backend and Next.js frontend"
	@echo "  make down          - Stop all development containers"

init:
	@chmod +x scripts/dev-init.sh
	@./scripts/dev-init.sh

build-sandbox: init
	docker build -f Dockerfile.sandbox -t artex-sandbox:polyglot .

dev: init
	$(COMPOSE_DEV) up -d --build postgres docker-socket-proxy artex-dev web-dev
	@echo "ARTEX Dev UI: http://localhost:5173 | API: http://localhost:8787"

dev-lab: init
	$(COMPOSE_DEV) --profile lab up -d --build postgres docker-socket-proxy artex-dev web-dev lab-juice-shop
	@echo "ARTEX Dev UI: http://localhost:5173 | API: http://localhost:8787 | Lab Target: http://lab-juice-shop:3000"

dev-ollama: init
	$(COMPOSE_DEV) --profile lab --profile local-llm up -d --build postgres docker-socket-proxy artex-dev web-dev ollama lab-juice-shop
	@echo "ARTEX Dev UI: http://localhost:5173 | Ollama: http://localhost:11434 | Lab Target: http://lab-juice-shop:3000"

down:
	$(COMPOSE_DEV) --profile lab --profile local-llm --profile gateway down --remove-orphans

logs:
	$(COMPOSE_DEV) logs -f artex-dev web-dev

test-go: init
	$(COMPOSE_DEV) run --rm --no-deps artex-dev go test ./agent/... ./server/... ./guard/... ./db/... ./config/...

test-web: init
	$(COMPOSE_DEV) run --rm --no-deps web-dev sh -c "if [ ! -x node_modules/.bin/next ]; then npm ci --no-audit --no-fund; fi && npm run test:i18n"

test: test-go test-web

build:
	docker build -t artex:local .

verify-llm:
	@chmod +x scripts/setup-open-weights-llm.sh
	@./scripts/setup-open-weights-llm.sh --verify
