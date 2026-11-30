# tramites-cli Makefile.
# All checking logic lives in scripts/check.sh: it is the single source of
# truth for "green", so this file never duplicates the linter list.
#
# The PENDIENTE list printed by scripts/check.sh is expected to shrink as
# backlog tasks land; the same list is repeated in `make check` output, never
# duplicated here.

BIN_DIR := bin

.PHONY: help build test check golden calendars bench fmt tidy

## help: list available targets (default)
help:
	@echo "tramites-cli targets:"
	@echo "  build       build the tramites binary into ./bin"
	@echo "  test        run the test suite"
	@echo "  check       full quality gate (delegates to scripts/check.sh)"
	@echo "  golden      run golden-file contract tests (JSON envelope and readable output)"
	@echo "  calendars   load and validate data/calendarios/ against the official resolutions"
	@echo "  bench       run benchmarks"
	@echo "  fmt         format all Go sources"
	@echo "  tidy        run go mod tidy"

## build: build the tramites binary (CGO-free per docs/ARRANQUE.md §8)
build:
	CGO_ENABLED=0 go build -o $(BIN_DIR)/ ./cmd/tramites

## test: run the test suite
test:
	CGO_ENABLED=0 go test ./...

## check: full quality gate; the logic lives in scripts/check.sh
check:
	bash scripts/check.sh

## golden: run golden-file contract tests (JSON envelope + readable output, CORE-01 T6)
golden:
	CGO_ENABLED=0 go test ./... -run Golden

## calendars: load and validate data/calendarios/ with internal/calendar (CAL-01)
calendars:
	bash scripts/check-calendars.sh

## bench: run benchmarks
bench:
	CGO_ENABLED=0 go test ./... -run '^$$' -bench . -benchmem

## fmt: format all Go sources
fmt:
	gofmt -w .

## tidy: tidy the Go module files
tidy:
	go mod tidy
