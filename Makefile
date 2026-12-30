GOLANGCI := go run github.com/golangci/golangci-lint/v2/cmd/golangci-lint@v2.16.0

.PHONY: build dev lint format test e2e

build: ## single binary with embedded frontend
	cd web && pnpm install && pnpm build
	CGO_ENABLED=0 go build -o habit-tracker ./cmd/habit-tracker

dev: ## API on :8080, frontend with hot reload on :5173
	trap 'kill 0' EXIT; go run ./cmd/habit-tracker & cd web && pnpm dev

lint: ## code style, types and architecture rules
	$(GOLANGCI) run ./...
	cd web && pnpm lint && pnpm format:check && pnpm exec vue-tsc -b

format:
	$(GOLANGCI) fmt
	cd web && pnpm format

test:
	go test -race ./...

e2e: build ## browser tests; run `pnpm exec playwright install chromium` in web/ once
	cd web && pnpm test:e2e
