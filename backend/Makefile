# AI Gateway — common tasks.
# `make <target>`. Targets that need env vars load .env automatically.

SHELL := /bin/bash
LOAD_ENV := set -a; [ -f .env ] && . ./.env; set +a;

VERSION_PKG := github.com/prasanga/ai-gateway/pkg/version
VERSION := $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
COMMIT := $(shell git rev-parse --short HEAD 2>/dev/null)
DATE := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS := -X $(VERSION_PKG).Version=$(VERSION) -X $(VERSION_PKG).Commit=$(COMMIT) -X $(VERSION_PKG).Date=$(DATE)

.PHONY: build gateway vet run migrate migrate-status \
        test test-unit test-integration test-live \
        bench load cover

## build: compile everything
build:
	go build ./...

## gateway: build the gateway binary with version metadata stamped in
gateway:
	go build -ldflags "$(LDFLAGS)" -o gateway ./cmd/gateway

## vet: static analysis
vet:
	go vet ./...

## run: start the gateway (loads .env)
run:
	$(LOAD_ENV) go run ./cmd/gateway

## migrate: apply pending DB migrations (embedded goose, no psql needed)
migrate: gateway
	$(LOAD_ENV) ./gateway migrate up

## migrate-status: show migration status
migrate-status: gateway
	$(LOAD_ENV) ./gateway migrate status

## test: build + vet + unit tests (fast, offline)
test: vet test-unit

## test-unit: fast unit tests (no DB, no network)
test-unit:
	go test ./test/unit/...

## cover: unit-test coverage of internal + pkg business logic
cover:
	go test -coverpkg=./internal/...,./pkg/... -coverprofile=coverage.out ./test/unit/... >/dev/null
	@go tool cover -func=coverage.out | tail -1

## bench: run Go benchmarks with allocation stats
bench:
	go test -bench=. -benchmem ./test/benchmark/...

## load: concurrent load harness (in-memory; reports p50/p95/p99)
load:
	go test -tags=load -run TestLoad -v ./test/benchmark/...

## test-integration: end-to-end tests against the real DB + mock GPT (loads .env)
test-integration:
	$(LOAD_ENV) go test -tags=integration ./test/integration/... -v

## test-live: live smoke test against the real OpenAI API (needs valid GPT_API_KEY)
test-live:
	$(LOAD_ENV) go test -tags=live ./test/integration/... -run TestLiveGPT -v
