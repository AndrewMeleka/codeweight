.PHONY: all build web test lint check clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/AndrewMeleka/codeweight/internal/version.Version=$(VERSION)

all: web build

## build: compile the binary (uses the committed web/dist)
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o codeweight ./cmd/codeweight

## web: rebuild the dashboard into web/dist (needs Node + pnpm)
web:
	pnpm --dir web install --frozen-lockfile
	pnpm --dir web build

test:
	go test -race ./...
	pnpm --dir web test

lint:
	go vet ./...
	golangci-lint run ./...
	pnpm --dir web typecheck

check: lint test

clean:
	rm -rf codeweight dist
