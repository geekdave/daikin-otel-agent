GO ?= go
VERSION ?= dev
REVISION := $(shell git rev-parse --verify HEAD 2>/dev/null || printf unknown)
BUILD_TIME := $(shell date -u +%Y-%m-%dT%H:%M:%SZ)
LDFLAGS = -s -w -X main.version=$(VERSION) -X main.revision=$(REVISION) -X main.buildTime=$(BUILD_TIME)
.PHONY: check test vet build acceptance promql vulnerability fuzz
check:
	test -z "$$($(GO) fmt ./...)"
	$(GO) vet ./...
	$(GO) test -race -cover ./...
	$(GO) mod verify
build:
	mkdir -p dist
	CGO_ENABLED=0 $(GO) build -trimpath -ldflags '$(LDFLAGS)' -o dist/daikin-agent ./cmd/daikin-agent
	$(GO) build -trimpath -o dist/daikin-inspect ./cmd/daikin-inspect
vulnerability:
	GOTOOLCHAIN=$$($(GO) env GOVERSION) $(GO) run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...
fuzz:
	$(GO) test ./internal/poller -run '^$$' -fuzz FuzzDecodeRawSnapshot -fuzztime 5s
	$(GO) test ./internal/normalizer -run '^$$' -fuzz FuzzOutdoorTemperature -fuzztime 5s
promql:
	docker run --rm --entrypoint promtool -v "$(CURDIR)/grafana:/work:ro" -w /work prom/prometheus:v3.15.0 test rules promql.test.yml
acceptance: check build vulnerability fuzz promql
