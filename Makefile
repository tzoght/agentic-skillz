GO      ?= /tmp/go/bin/go
GOPATH  ?= /tmp/gopath
BINARY  := skillz
PKG     := ./cmd/skillz
OUT     := bin/$(BINARY)

OP_VERSION  ?= 2.29.0
OP_ARCH     := $(shell uname -m | sed 's/x86_64/amd64/;s/arm64/arm64/')
OP_ZIP      := op_darwin_$(OP_ARCH)_v$(OP_VERSION).zip
OP_URL      := https://cache.agilebits.com/dist/1P/op2/pkg/v$(OP_VERSION)/$(OP_ZIP)
OP_DEST     ?= $(HOME)/.local/bin/op

.DEFAULT_GOAL := help

.PHONY: help build install install-op fmt lint test test-unit test-integration ci clean dev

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

## install-op: install the 1Password CLI (op) — skips if already present
install-op:
	@if command -v op >/dev/null 2>&1; then \
		echo "op already installed: $$(op --version)"; \
	elif command -v brew >/dev/null 2>&1; then \
		echo "Installing op via Homebrew…"; \
		brew install 1password-cli; \
	else \
		echo "Downloading op v$(OP_VERSION) for darwin/$(OP_ARCH)…"; \
		curl -fsSL "$(OP_URL)" -o /tmp/$(OP_ZIP); \
		unzip -o /tmp/$(OP_ZIP) op -d /tmp/op-install; \
		chmod +x /tmp/op-install/op; \
		echo "Installing to $(OP_DEST)…"; \
		mkdir -p "$(dir $(OP_DEST))"; \
		mv /tmp/op-install/op $(OP_DEST); \
		rm -rf /tmp/$(OP_ZIP) /tmp/op-install; \
		echo "Installed: $$(op --version)"; \
	fi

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
