GO      ?= go
VERSION ?= $(shell git describe --tags --always --dirty 2>/dev/null || echo dev)
# -s -w drop the symbol and debug tables (about 16 MB → 10 MB); panics still
# print a stack trace.
LDFLAGS := -s -w -X github.com/sagnik26/macdoc/internal/cli.version=$(VERSION)

.PHONY: eval eval-all eval-inspect build helper install uninstall test cover lint importcheck forbidcheck threatcheck vulncheck fuzz check clean demo

build:
	$(GO) build -ldflags "$(LDFLAGS)" -o bin/macdoc ./cmd/macdoc

# The Swift helper behind `macdoc ask` (ADR 0019): bin/macdoc-ask, next to
# bin/macdoc. Needs swiftc and a macOS 26 SDK; macdoc works without it.
helper:
	./scripts/helper.sh bin

# Install into a directory on your PATH (default ~/.local/bin).
BINDIR ?= $(HOME)/.local/bin

install: build
	mkdir -p $(BINDIR)
	install -m 0755 bin/macdoc $(BINDIR)/macdoc
	@if [ -f bin/macdoc-ask ]; then install -m 0755 bin/macdoc-ask $(BINDIR)/macdoc-ask; echo "installed $(BINDIR)/macdoc-ask"; fi
	@echo "installed $(BINDIR)/macdoc"

uninstall:
	rm -f $(BINDIR)/macdoc $(BINDIR)/macdoc-ask

test:
	$(GO) test -race ./...

# Coverage across packages. Tests live in each package's tests/ folder, so a
# plain `go test -cover ./internal/x` reports 0% for the package they test.
cover:
	$(GO) test -count=1 -coverpkg=./internal/...,./tools/...,./cmd/... -coverprofile=coverage.out ./...
	$(GO) tool cover -func=coverage.out | tail -1

lint:
	golangci-lint run ./...

importcheck:
	./scripts/imports.sh

forbidcheck:
	./scripts/forbidden.sh

# Every test that docs/safety/threat-model.md names must still exist.
threatcheck:
	./scripts/threats.sh

# Known vulnerabilities in what the module actually calls (pinned version).
vulncheck:
	$(GO) run golang.org/x/vuln/cmd/govulncheck@v1.9.0 ./...

fuzz:
	$(GO) test -run='^$$' -fuzz=FuzzCanonicalize -fuzztime=30s ./internal/safety
	$(GO) test -run='^$$' -fuzz=FuzzCheckTarget -fuzztime=30s ./internal/safety

check: test lint importcheck forbidcheck threatcheck

# Dev-only ask evals (docs/adr/0021, evals/README.md). `eval` runs the seed
# cases against the real on-device model: it needs `make helper`, macOS 26 or
# later and Apple Intelligence, and it is not part of `check`.
# Usage: make eval-inspect Q="why is my Mac full" FIXTURE=ios-dev
eval:
	$(GO) run ./tools/askeval live

# Everything in one go: the no-model tests, then the live suite, then a report
# of what passed, what failed and why (evals/results/latest.md).
# Usage: make eval-all           (add ARGS="--k 1" for a quick run)
eval-all:
	@$(GO) test -count=1 ./internal/ask/... && echo "no-model tests: PASS" || { echo "no-model tests: FAIL (fix these first)"; exit 1; }
	@$(GO) run ./tools/askeval live $(ARGS)

eval-inspect:
	$(GO) run ./tools/askeval inspect "$(Q)" --fixture $(or $(FIXTURE),ios-dev)

# Record docs/demo.gif from docs/demo.tape. Needs VHS
# (https://github.com/charmbracelet/vhs) and a Mac: the tape runs macdoc.
demo: build
	PATH="$(CURDIR)/bin:$$PATH" vhs docs/demo.tape

clean:
	rm -rf bin
