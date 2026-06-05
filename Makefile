GO      ?= go
GOPATH  ?= /tmp/gopath
GOBIN   ?= $(HOME)/.local/go/bin
WAILS   ?= $(shell command -v wails 2>/dev/null || printf "$(GOBIN)/wails")
BINARY  := skillz
PKG     := .
OUT     := bin/$(BINARY)

OP_VAULT    ?= agentic-skillz
OP_ITEM     ?= agentic-skillz
OP_VERSION  ?= 2.29.0
OP_ARCH     := $(shell uname -m | sed 's/x86_64/amd64/;s/arm64/arm64/')
OP_ZIP      := op_darwin_$(OP_ARCH)_v$(OP_VERSION).zip
OP_URL      := https://cache.agilebits.com/dist/1P/op2/pkg/v$(OP_VERSION)/$(OP_ZIP)
OP_DEST     ?= $(HOME)/.local/bin/op

.DEFAULT_GOAL := help

.PHONY: help build build-cli install install-wails install-op signin-op bootstrap-vault fmt lint test test-unit test-integration ci clean dev package

## help: print all available targets
help:
	@grep -E '^##' Makefile | sed 's/## //' | column -t -s ':'

## build: build the Wails desktop app
build: install-wails
	$(WAILS) build

## build-cli: compile the legacy CLI binary to bin/skillz-cli
build-cli:
	@mkdir -p bin
	GOPATH=$(GOPATH) $(GO) build -o bin/skillz-cli ./cmd/skillz
	@echo "Built bin/skillz-cli"

## install: install the Wails desktop binary
install: build

## install-wails: install the Wails v2 CLI if needed
install-wails:
	@if command -v "$(WAILS)" >/dev/null 2>&1; then \
		echo "wails already installed"; \
		"$(WAILS)" version; \
	else \
		echo "Installing Wails v2 CLI to $(GOBIN)"; \
		mkdir -p "$(GOBIN)"; \
		GOBIN="$(GOBIN)" $(GO) install github.com/wailsapp/wails/v2/cmd/wails@latest; \
	fi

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

## signin-op: sign in to the 1Password CLI
signin-op: install-op
	@if op whoami >/dev/null 2>&1; then \
		echo "Already signed in to 1Password: $$(op whoami)"; \
	else \
		op signin; \
	fi

## bootstrap-vault: seed $(OP_VAULT) with one prefixed Secure Note per artifact kind
bootstrap-vault: signin-op
	@set -eu; \
	vault="$(OP_VAULT)"; \
	if ! op whoami >/dev/null 2>&1; then \
		echo "Not signed in to 1Password. Run: make signin-op"; \
		exit 1; \
	fi; \
	op vault get "$$vault" >/dev/null; \
	seed_note() { \
		title="$$1"; \
		body="$$2"; \
		if op item get "$$title" --vault "$$vault" >/dev/null 2>&1; then \
			echo "Updating $$vault/$$title"; \
			op item edit "$$title" --vault "$$vault" "notesPlain=$$body" >/dev/null; \
		else \
			echo "Creating $$vault/$$title"; \
			op item create --category "Secure Note" --title "$$title" --vault "$$vault" "notesPlain=$$body" >/dev/null; \
		fi; \
	}; \
	seed_note "skl:bootstrap-skill" "$$(printf '%s\n\n%s\n' "# Bootstrap skill" "Use this starter skill to document a reusable agent workflow.")"; \
	seed_note "cmd:bootstrap-command" "$$(printf '%s\n\n%s\n' "# Bootstrap command" "Use this starter command to capture a repeatable prompt or CLI action.")"; \
	seed_note "rul:bootstrap-rule" "$$(printf '%s\n\n%s\n' "# Bootstrap rule" "Use this starter rule to record persistent guidance for agent behavior.")"; \
	echo "Seeded $$vault with skl:bootstrap-skill, cmd:bootstrap-command, and rul:bootstrap-rule."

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
	rm -rf bin/ build/bin frontend/dist frontend/node_modules

## dev: run the Wails desktop app in development mode
dev: install-wails
	$(WAILS) dev

## package: build the macOS .app bundle
package: build
