# Smart Campaign Composer - developer commands.
# Needs only Docker (Compose v2.24+) and GNU Make 3.81+; no Go or Node on the host.
# Keep this file compatible with GNU Make 3.81 (macOS default): no .ONESHELL,
# no $(file ...), no != assignments. Recipes are POSIX sh.

SHELL := /bin/sh
.DEFAULT_GOAL := help
.NOTPARALLEL:

COMPOSE      := docker compose -f compose.yaml
TEST_PROJECT ?= scc-test
TEST_COMPOSE := docker compose -f compose.test.yaml -p $(TEST_PROJECT)
LONG_RUNNING := postgres mock-llm mock-provider api worker web
SERVICE      ?=

# Must match the ARG defaults in backend/Dockerfile and web/Dockerfile (a policy test checks this).
GO_IMAGE   := golang:1.27.4-trixie@sha256:430985542100b871e108ccc00e8dcc5eef08ca14ee5825e98ebf563d8ffec4ee
NODE_IMAGE := node:26.13.1-alpine3.24@sha256:6bd9ab43c0ec0190ca7b2d193906cb8b7edf6e7f4afa43ddeccd6452710bffb5
ACTIONLINT_IMAGE := rhysd/actionlint:1.7.12@sha256:b1934ee5f1c509618f2508e6eb47ee0d3520686341fec936f3b79331f9315667

.PHONY: help up down reset logs ps test lint actionlint smoke api-smoke e2e screenshots send-check metrics chaos provider-faults scale-check smoke-live image-scan verify docs-check scrub-check secrets-scan hooks go-tidy web-lock psql

help: ## Show this help
	@awk 'BEGIN {FS = ":.*## "; printf "Usage: make <target>\n\nTargets:\n"} /^[a-zA-Z0-9_.-]+:[^=]*## / {printf "  %-12s %s\n", $$1, $$2}' Makefile

up: ## Build and start the stack in the background; wait until healthy
	$(COMPOSE) up -d --build --wait --wait-timeout 300 $(LONG_RUNNING)
	@port=$$($(COMPOSE) port web 8080 2>/dev/null | sed 's/.*://'); echo "Web UI: http://127.0.0.1:$${port:-8088}"

down: ## Stop the stack (keeps the database volume)
	$(COMPOSE) down --remove-orphans

reset: ## Stop the stack and delete the database volume (re-seeds on next up)
	$(COMPOSE) down -v --remove-orphans

logs: ## Follow logs (all services, or SERVICE=api)
	$(COMPOSE) logs -f --tail=200 $(SERVICE)

ps: ## Show service status
	$(COMPOSE) ps -a

test: ## Run backend and frontend tests in an isolated, offline compose project
	@$(TEST_COMPOSE) down -v --remove-orphans >/dev/null 2>&1 || true
	$(TEST_COMPOSE) build backend-test web-test
	@rc=0; \
	trap '$(TEST_COMPOSE) down -v --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
	$(TEST_COMPOSE) run --rm backend-test || rc=1; \
	$(TEST_COMPOSE) run --rm web-test || rc=1; \
	exit $$rc

lint: ## Run the Go, TypeScript/Vue and GitHub Actions linters in containers
	$(TEST_COMPOSE) build backend-lint web-lint
	@rc=0; \
	trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
	$(TEST_COMPOSE) run --rm backend-lint || rc=1; \
	$(TEST_COMPOSE) run --rm web-lint || rc=1; \
	$(MAKE) --no-print-directory actionlint || rc=1; \
	exit $$rc

actionlint: ## Lint the GitHub Actions workflows (also part of make lint)
	docker run --rm --network none -v "$(CURDIR):/repo:ro" -w /repo $(ACTIONLINT_IMAGE) -color

smoke: ## Check the running stack from the host (needs curl)
	@sh scripts/smoke.sh

api-smoke: ## Run the sample brief through the running stack via nginx (needs curl)
	@sh scripts/api-smoke.sh

e2e: ## Browser test (Playwright) in the running stack: the sample brief from the new campaign page to a completed send, then the send-check
	@sh scripts/e2e.sh

screenshots: ## README screenshots into docs/img/ (desktop and phone width) from the same browser flow, with the mock LLM
	@SCREENSHOTS=1 sh scripts/e2e.sh

send-check: ## Compare a finished send with the mock provider's records (CAMPAIGN=<id>; CRASH=1 after a crash, OUTAGE=1 after an outage)
	@sh scripts/send-check.sh "$$CAMPAIGN"

metrics: ## Print the scc_* metrics of the running api and worker (inside the network)
	@for s in api worker; do \
		echo "# $$s"; \
		out=$$($(COMPOSE) exec -T $$s /usr/local/bin/probe -body http://127.0.0.1:8080/metrics) || exit 1; \
		printf '%s\n' "$$out" | grep '^scc_' || echo "(no scc_ samples yet)"; \
	done

chaos: ## Break the running stack on purpose (worker kill, outages, 100% faults, rate); STEP=<steps>
	@sh scripts/chaos.sh $(STEP)

image-scan: ## Scan the stack's images for known vulnerabilities (Trivy; needs network); fails on a fixable CRITICAL
	@sh scripts/image-scan.sh

smoke-live: ## With an Anthropic API key: the sample brief's audience and content through the real API (no send)
	@sh scripts/smoke-live.sh

scale-check: ## R37b: count and queuing times with 100,000 users in a separate compose project
	@sh scripts/scale-check.sh

provider-faults: ## Recreate the mock provider with fault percentages (P5XX, P429, PTIMEOUT; default 5 3 1)
	MOCK_PROVIDER_5XX_PERCENT=$(or $(P5XX),5) MOCK_PROVIDER_429_PERCENT=$(or $(P429),3) \
		MOCK_PROVIDER_TIMEOUT_PERCENT=$(or $(PTIMEOUT),1) $(COMPOSE) up -d --wait mock-provider

verify: ## Phase check: lint, test, stack health, the API smoke test and the browser test; stops at the first failure
	@sh scripts/verify.sh

docs-check: ## Check that every make target mentioned in the docs exists
	@rc=0; \
	trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
	$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/docscheck /repo || rc=1; \
	exit $$rc

scrub-check: ## Scan ai-sessions/ for secrets and personal data
	@rc=0; \
	trap '$(TEST_COMPOSE) down --remove-orphans >/dev/null 2>&1' EXIT INT TERM; \
	$(TEST_COMPOSE) run --rm --build tools /usr/local/bin/scrub /repo/ai-sessions || rc=1; \
	exit $$rc

secrets-scan: ## Scan the git history and every committable file (ai-sessions/ included) with gitleaks
	@sh scripts/secrets-scan.sh

hooks: ## Install the git pre-commit hook (gitleaks secret scan) in this clone
	git config core.hooksPath .githooks
	@echo "pre-commit hook active: .githooks/pre-commit runs gitleaks in Docker on every commit"

go-tidy: ## Run go mod tidy in a container (no host Go needed)
	docker run --rm -v "$(CURDIR)/backend:/src" -w /src --user "$$(id -u):$$(id -g)" \
		-e HOME=/tmp -e GOCACHE=/tmp/gocache -e GOMODCACHE=/tmp/gomod -e GOTOOLCHAIN=local \
		$(GO_IMAGE) go mod tidy

web-lock: ## Regenerate web/package-lock.json and web/e2e/package-lock.json in a container (no host Node needed)
	for d in web web/e2e; do \
		docker run --rm -v "$(CURDIR)/$$d:/app" -w /app --user "$$(id -u):$$(id -g)" \
			-e HOME=/tmp -e npm_config_cache=/tmp/.npm -e npm_config_update_notifier=false \
			$(NODE_IMAGE) npm install --package-lock-only --no-audit --no-fund || exit 1; \
	done

psql: ## Open psql in the database as the migration (admin) role
	$(COMPOSE) exec postgres psql -U scc_migrator -d scc
