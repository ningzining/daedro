MODULE := {{.Module}}

.DEFAULT_GOAL := all

.PHONY: all
all: build ## Build the application binary

.PHONY: build
build: ## Build the application binary
	@go build -trimpath -o bin/$(MODULE) ./cmd/$(MODULE)

.PHONY: test
test: ## Run tests
	@go test ./...

.PHONY: swag
swag: ## Generate Swagger docs from api comments
	@swag init -g cmd/$(MODULE)/main.go -o api/docs --parseInternal

.PHONY: help
help: ## Show this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | \
		awk 'BEGIN {FS = ":.*?## "}; {printf "  \033[36m%-15s\033[0m %s\n", $$1, $$2}'

.PHONY: clean
clean: ## Remove build artifacts
	@rm -rf bin/ coverage.out
