.PHONY: all build test lint check clean

VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
LDFLAGS := -s -w -X github.com/AndrewMeleka/codeweight/internal/version.Version=$(VERSION)

all: build

## build: compile the binary
build:
	CGO_ENABLED=0 go build -trimpath -ldflags "$(LDFLAGS)" -o codeweight ./cmd/codeweight

test:
	go test -race ./...

lint:
	go vet ./...
	golangci-lint run ./...

check: lint test

clean:
	rm -rf codeweight dist
