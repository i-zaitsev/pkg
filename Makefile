GO=go
# golangci-lint cannot type-check with a newer local Go than the one it was built for:
# the linter runs with the toolchain that go.mod declares
LINT_TOOLCHAIN ?= go$(shell $(GO) list -m -f '{{.GoVersion}}')

.PHONY: all test test-v lint fmt vet ci

all: lint test

test:
	$(GO) test -race ./...

test-v:
	$(GO) test -race -v ./...

lint: fmt vet ci

fmt:
	$(GO) fmt ./...

vet:
	$(GO) vet ./...

ci:
	GOTOOLCHAIN=$(LINT_TOOLCHAIN) golangci-lint run
