# voice — macOS text-to-speech CLI + MCP server
#
#   make            build + run vet + tests + line check
#   make build      Go binary → bin/voice
#   make test       go test ./...
#   make check      fmt-check + vet + test + check-lines
#   make mcp        run the MCP server on stdio

GO      ?= go
ROOT    := $(abspath $(dir $(lastword $(MAKEFILE_LIST))))
BIN     := $(ROOT)/bin
GODIR   := $(ROOT)/go
LINECAP := 800

.PHONY: all build test vet fmt fmt-check check-lines check mcp clean

all: build check

build:
	cd $(GODIR) && $(GO) build -o $(BIN)/voice ./cmd/voice

test:
	cd $(GODIR) && $(GO) test ./...

vet:
	cd $(GODIR) && $(GO) vet ./...

fmt:
	cd $(GODIR) && gofmt -w ./cmd ./internal

fmt-check:
	@out=$$(cd $(GODIR) && gofmt -l ./cmd ./internal); \
	if [ -n "$$out" ]; then echo "gofmt needed:"; echo "$$out"; exit 1; fi

check-lines:
	@bad=0; \
	for f in $$(find $(GODIR)/cmd $(GODIR)/internal -name '*.go'); do \
		n=$$(wc -l < "$$f" | tr -d ' '); \
		if [ "$$n" -gt $(LINECAP) ]; then echo "$$f: $$n lines (> $(LINECAP))"; bad=1; fi; \
	done; \
	exit $$bad

check: fmt-check vet test check-lines
	@echo "voice: all checks passed"

mcp: build
	$(BIN)/voice mcp

clean:
	rm -rf $(BIN)/voice
