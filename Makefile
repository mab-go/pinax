# Pinax's checks. Run make setup once, to install the pinned tools into bin/.
#
# Every go command here runs on the Go that go.mod names, so the tests and the lint
# see what a module that uses Pinax at that version would see. Go fetches that
# toolchain if it isn't installed.

GO_VERSION := 1.26.11
export GOTOOLCHAIN := go$(GO_VERSION)

GOLANGCI_LINT_VERSION ?= v2.11.3

BIN := bin
GOLANGCI := $(BIN)/golangci-lint
BANNER := docs/banner

.DEFAULT_GOAL := help
.PHONY: help setup test lint fused\:check banner banner\:check words\:check words\:pr check check\:no-secrets

help: ## List the targets
	@grep -E '^([a-zA-Z_-]|\\:)+:.*## ' $(MAKEFILE_LIST) | sed -E 's/^(([a-zA-Z_-]|\\:)+):[^#]*## /\1\t/; s/\\:/:/g' | expand -t 22

setup: ## Install golangci-lint into bin/, built with the Go that go.mod names
	GOBIN=$(abspath $(BIN)) go install github.com/golangci/golangci-lint/v2/cmd/golangci-lint@$(GOLANGCI_LINT_VERSION)

test: ## Run the tests (go test ./<pkg> -update rewrites that package's golden files in its testdata/)
	go test ./...

lint: ## Lint with .golangci.yml
	@test -x $(GOLANGCI) || (echo "Run 'make setup' to install golangci-lint" && exit 1)
	$(GOLANGCI) run ./...

fused\:check: ## Fail if Go fuses a multiply and an add anywhere in the module, built for arm64 or amd64 v3
	scripts/check-fused.sh

banner: ## Draw Pinax's own banner, social preview, and mark into docs/banner
	go -C $(BANNER) run . -out .

banner\:check: ## Fail if a committed banner file differs from what docs/banner draws
	go -C $(BANNER) run . -out . -check

words\:check: ## Check the tree and all history against the private word list, kept outside the repo
	scripts/check-words.sh

words\:pr: ## Run the word check on pull request PR=<n> and, on a pass, set its words status
	scripts/check-pr-words.sh $(PR)

check: check\:no-secrets words\:check ## Run everything CI runs

check\:no-secrets: test lint fused\:check banner\:check ## Run everything but words:check, as CI does on a pull request, which GitHub gives no secrets
