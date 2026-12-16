SHELL := /bin/bash
ENV := set -a; . ./.env; set +a;
COMPOSE := docker compose --env-file .env

.PHONY: env db-up db-ready db-ps migrate migrate-status bootstrap-admin api \
        landing-build admin-install admin-dev admin-build admin-serve \
        mobile-get mobile-format mobile-analyze mobile-test mobile-build \
        backend-check admin-check check ci help

help:
	@echo "VendorSaathi targets: env db-up db-ready migrate migrate-status bootstrap-admin api"
	@echo "                      landing-build admin-install admin-dev admin-build admin-serve"
	@echo "                      mobile-get mobile-analyze mobile-test mobile-build"
	@echo "                      backend-check admin-check check"

env:
	@test -f .env || cp .env.example .env
	@echo "Use .env for local secrets; never commit it."

db-up: env
	$(COMPOSE) up -d --no-recreate postgres

db-ready: env
	$(COMPOSE) exec -T postgres sh -c 'pg_isready -U "$$POSTGRES_USER" -d "$$POSTGRES_DB"'

db-ps: env
	$(COMPOSE) ps

migrate: env
	$(ENV) cd backend && go run ./cmd/migrate up

migrate-status: env
	$(ENV) cd backend && go run ./cmd/migrate status

bootstrap-admin: env
	$(ENV) cd backend && go run ./cmd/bootstrap-admin

api: env
	$(ENV) cd backend && go run ./cmd/api

landing-build: env
	$(ENV) cd development/landing && npm run build

admin-install:
	cd admin_web && npm install

admin-dev: env
	$(ENV) cd admin_web && npm run dev

admin-build:
	cd admin_web && npm run build

admin-serve: landing-build admin-build
	$(ENV) node admin_web/server.mjs

mobile-get:
	@for app in mobile/customer_app mobile/vendor_agent_app; do \
	  echo "==> flutter pub get: $$app"; \
	  (cd $$app && flutter pub get) || exit 1; \
	done

mobile-format:
	@for app in mobile/customer_app mobile/vendor_agent_app; do \
	  echo "==> dart format: $$app"; \
	  (cd $$app && dart format --output=none --set-exit-if-changed .) || exit 1; \
	done

mobile-analyze:
	@for app in mobile/customer_app mobile/vendor_agent_app; do \
	  echo "==> flutter analyze: $$app"; \
	  (cd $$app && flutter analyze) || exit 1; \
	done

mobile-test:
	@for app in mobile/customer_app mobile/vendor_agent_app; do \
	  echo "==> flutter test: $$app"; \
	  (cd $$app && flutter test) || exit 1; \
	done

mobile-build:
	@for app in mobile/customer_app mobile/vendor_agent_app; do \
	  echo "==> flutter build apk --debug: $$app"; \
	  (cd $$app && flutter build apk --debug) || exit 1; \
	done

backend-check: env
	$(ENV) bash -c 'cd backend && test -z "$$(gofmt -l .)" && go vet ./... && go test ./...'

admin-check: admin-install
	cd admin_web && npm test && npm run build

check: backend-check mobile-format mobile-analyze mobile-test landing-build admin-check

ci: check mobile-build
