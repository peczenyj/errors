GO            ?= go
# golangci-lint is the only tool to install (make check-tools tells you what
# is missing); CI pins the same version.
GOLANGCI_LINT ?= golangci-lint
GOLANGCI_LINT_MOD     := github.com/golangci/golangci-lint/v2
# Keep in sync with the golangci-lint-action version in .github/workflows/ci.yml.
GOLANGCI_LINT_VERSION := v2.15.0
GOLANGCI_LINT_INSTALL := https://golangci-lint.run/docs/welcome/install/
# git-cliff writes CHANGELOG.md from the git history (cliff.toml).
GIT_CLIFF     ?= git-cliff
COVERPROFILE  ?= coverage.out

.DEFAULT_GOAL := help
# Workflow targets (task, ci) chain their steps as prerequisites, which make
# runs left to right. .NOTPARALLEL keeps that order under make -j: go already
# builds and tests in parallel on its own.
.NOTPARALLEL:
.PHONY: help task ci check-tools check-golangci-lint test cover lint lint-fix fmt fmt-check mod-check tidy changelog changelog-unreleased clean

help: ## Show available targets
	@grep -E '^[a-z-]+:.*## ' $(MAKEFILE_LIST) | awk 'BEGIN{FS=":.*## "}{printf "  %-20s %s\n",$$1,$$2}'

task: tidy lint-fix fmt ci ## Before a commit: tidy, fix, format, then run ci (edits files)

ci: mod-check fmt-check lint cover ## All checks, read-only: mod-check, fmt-check, lint, cover (same as CI)

check-tools: check-golangci-lint ## Check golangci-lint: missing → error with how to install it; other version → warning

check-golangci-lint:
	@bash scripts/check-tool.sh GOLANGCI_LINT $(GOLANGCI_LINT) $(GOLANGCI_LINT_MOD) $(GOLANGCI_LINT_VERSION) "$(GOLANGCI_LINT_INSTALL)"

test: ## Run all tests with the race detector
	$(GO) test -race -count=1 ./...

cover: ## Run tests with a coverage summary
	$(GO) test -race -covermode=atomic -coverprofile=$(COVERPROFILE) ./...
	$(GO) tool cover -func=$(COVERPROFILE) | tail -1

lint: check-golangci-lint ## go vet + golangci-lint
	$(GO) vet ./...
	$(GOLANGCI_LINT) run ./...

lint-fix: check-golangci-lint ## go fix + golangci-lint --fix (edits files)
	$(GO) fix ./...
	$(GOLANGCI_LINT) run --fix ./...

fmt: check-golangci-lint ## Format the code (gofumpt + gci)
	$(GOLANGCI_LINT) fmt ./...

fmt-check: check-golangci-lint ## Fail if any file is not formatted
	$(GOLANGCI_LINT) fmt --diff ./...

mod-check: ## Fail if go.mod/go.sum need tidying (read-only, needs go 1.23+), then verify
	$(GO) mod tidy -diff
	$(GO) mod verify

tidy: ## go mod tidy + verify
	$(GO) mod tidy && $(GO) mod verify

changelog: ## Regenerate CHANGELOG.md from the git history (git-cliff)
	$(GIT_CLIFF) -o CHANGELOG.md

changelog-unreleased: ## Preview the next release's changelog section (git-cliff)
	$(GIT_CLIFF) --unreleased

print-%: # make print-COVERPROFILE: print a variable
	@echo '$($*)'

clean: ## Remove build artefacts
	rm -f coverage.out coverage.txt
