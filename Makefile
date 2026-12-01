GOLANGCI_LINT ?= golangci-lint

.PHONY: lint test migrate seed
lint:
	test -z "$$(gofmt -l backend)"
	cd backend && go vet ./...
	cd backend && $(GOLANGCI_LINT) run
	cd frontend && npm run lint

test:
	cd backend && go test ./... -race -cover
	bash deploy/test-receive-release.sh
	bash deploy/test-deploy.sh

migrate:
	docker compose run --rm --build migrate

seed:
	docker compose run --rm --build -e DEMO_PASSWORD migrate seed


.PHONY: test-stage2
test-stage2:
	@test -n "$(AUTH_TEST_DATABASE_URL)"
	cd backend && go test -race -coverpkg=./internal/subscription,./internal/bonus,./internal/payment -coverprofile=stage2.cover ./internal/subscription ./internal/bonus ./internal/payment
	cd backend && go tool cover -func=stage2.cover | awk '/^total:/ {print; found=1; if ($$3+0 < 70) exit 1} END {if (!found) exit 1}'
