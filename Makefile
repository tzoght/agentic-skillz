GO      ?= /tmp/go/bin/go
GOPATH  ?= /tmp/gopath
BINARY  := skillz
PKG     := ./cmd/skillz
OUT     := bin/$(BINARY)

.DEFAULT_GOAL := help

.PHONY: help build install fmt lint test test-unit test-integration ci clean dev

## help: print all available targets
help:
	@grep -E '^##' Makefile | sed 's/## //' | column -t -s ':'

## build: compile the skillz binary to bin/
build:
	@mkdir -p bin
	GOPATH=$(GOPATH) $(GO) build -o $(OUT) $(PKG)
	@echo "Built $(OUT)"

## install: install skillz to $(GOPATH)/bin
install:
	GOPATH=$(GOPATH) $(GO) install $(PKG)

## fmt: auto-format Go source files
fmt:
	GOPATH=$(GOPATH) $(GO) fmt ./...

## lint: run go vet (add golangci-lint if available)
lint:
	GOPATH=$(GOPATH) $(GO) vet ./...

## test: run the full test suite
test:
	GOPATH=$(GOPATH) $(GO) test ./...

## test-unit: run only unit tests (short mode)
test-unit:
	GOPATH=$(GOPATH) $(GO) test -short ./...

## test-integration: run integration tests (requires op CLI + vault)
test-integration:
	GOPATH=$(GOPATH) $(GO) test -run Integration ./...

## ci: fmt + lint + test + build (pre-PR gate)
ci: fmt lint test build

## clean: remove build artifacts
clean:
	rm -rf bin/

## dev: run the shell in the current directory
dev: build
	./$(OUT) shell
