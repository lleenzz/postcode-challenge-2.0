GOLANGCI_LINT ?= golangci-lint

.PHONY: lint test migrate seed
lint:
	test -z "$$(gofmt -l backend)"
	cd backend && go vet ./...
	cd backend && $(GOLANGCI_LINT) run
	cd frontend && npm run lint

test:
	cd backend && go test ./... -race -cover

migrate:
	docker compose run --rm --build migrate

seed:
	docker compose run --rm --build -e DEMO_PASSWORD migrate seed
