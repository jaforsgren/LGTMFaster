.PHONY: build clean test lint fmt install release-check snapshot help

BINARY_NAME=lgtmfaster
VERSION?=dev
GIT_COMMIT=$(shell git rev-parse --short HEAD 2>/dev/null || echo "none")
BUILD_DATE=$(shell date -u +"%Y-%m-%dT%H:%M:%SZ")
# Public OAuth client IDs built into the binary, from .env when it exists (it is git-ignored);
# empty leaves them to config.json or the environment.
-include .env
LGTMFASTER_GITHUB_CLIENT_ID?=
LGTMFASTER_AZURE_CLIENT_ID?=
LDFLAGS=-ldflags "-X github.com/johanforsgren/lgtmfaster/internal/version.Version=$(VERSION) \
	-X github.com/johanforsgren/lgtmfaster/internal/version.GitCommit=$(GIT_COMMIT) \
	-X github.com/johanforsgren/lgtmfaster/internal/version.BuildDate=$(BUILD_DATE) \
	-X github.com/johanforsgren/lgtmfaster/internal/auth.DefaultGitHubClientID=$(LGTMFASTER_GITHUB_CLIENT_ID) \
	-X github.com/johanforsgren/lgtmfaster/internal/auth.DefaultAzureClientID=$(LGTMFASTER_AZURE_CLIENT_ID)"

build: ## Build the binary
	go build $(LDFLAGS) -o $(BINARY_NAME) ./cmd/lgtmfaster

clean: ## Remove build artifacts
	rm -f $(BINARY_NAME)
	go clean

test: ## Run tests
	go test -v -race -coverprofile=coverage.out ./...

lint: ## Run linter
	golangci-lint run

fmt: ## Format code
	go fmt ./...
	gofumpt -l -w .

install: ## Install the binary
	go install $(LDFLAGS) ./cmd/lgtmfaster

release-check: ## Validate .goreleaser.yaml (needs goreleaser)
	goreleaser check

snapshot: ## Build every release archive locally into dist/ without publishing (needs goreleaser)
	goreleaser release --snapshot --clean

help: ## Display this help
	@grep -E '^[a-zA-Z_-]+:.*?## .*$$' $(MAKEFILE_LIST) | sort | awk 'BEGIN {FS = ":.*?## "}; {printf "\033[36m%-15s\033[0m %s\n", $$1, $$2}'

.DEFAULT_GOAL := help
