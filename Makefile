GO ?= go
GO_FILES := $(shell find . -name '*.go' -not -path './.idea/*')

.DEFAULT_GOAL := help

.PHONY: help run test lint fmt vet build

help:
	@printf "Targets:\n"
	@printf "  run   - run the game window\n"
	@printf "  test  - run go test ./...\n"
	@printf "  lint  - run golangci-lint if available, otherwise go vet + gofmt check\n"
	@printf "  fmt   - format all Go files\n"
	@printf "  vet   - run go vet ./...\n"
	@printf "  build - build all packages\n"

run:
	$(GO) run .

test:
	$(GO) test ./...

vet:
	$(GO) vet ./...

fmt:
	gofmt -w $(GO_FILES)

build:
	$(GO) build ./...

lint:
	@if command -v golangci-lint >/dev/null 2>&1; then \
		golangci-lint run ./...; \
	else \
		$(GO) vet ./...; \
	fi
	@diff=$$(gofmt -l $(GO_FILES)); test -z "$$diff"
