#!/usr/bin/env bash
# check.sh is the single source of truth for the "green" gate of tramites-cli.
# The Makefile and CI both delegate here; the linter list is defined only in
# this file.
#
# Output contract:
#   ==> ...           an existing check actually ran; its failure exits non-zero.
#   SKIP: ...         an optional tool (staticcheck, govulncheck) is missing;
#                     --strict turns every SKIP into a failure instead.
#   PENDIENTE: ...    a gate named by AGENTS.md §1 that has nothing to run
#                     yet. It is reported with the task that brings it. It
#                     does not fail the run, and it never counts as green:
#                     a check that pretends to be green is worse than no
#                     check. This list is EXPECTED TO SHRINK as backlog
#                     tasks land; the one-rule summary: no silent green.
#
# Usage: scripts/check.sh [--strict]
#   --strict  treat a missing optional tool (staticcheck, govulncheck) as a
#             failure instead of a skip.
#
# Runs on Linux, macOS and Git Bash on Windows. Does not require make.
# No check here touches the network.
set -euo pipefail

strict=false
for arg in "$@"; do
  case "$arg" in
    --strict) strict=true ;;
    *)
      echo "check.sh: unknown argument: $arg" >&2
      exit 2
      ;;
  esac
done

# Always run from the repository root, whatever the caller's cwd is.
cd "$(dirname "$0")/.."

# CGO stays off on every target (AGENTS.md §5.1; the rule it enforces is
# "CGO_ENABLED=0 compiles on Linux, macOS and Windows").
export CGO_ENABLED=0

step() { echo "==> $*"; }

skip_or_fail() {
  local tool="$1"
  if [ "$strict" = true ]; then
    echo "FAIL: $tool is required with --strict (CI installs it)" >&2
    exit 1
  fi
  echo "SKIP: $tool not installed (CI installs it)"
}

step "gofmt"
unformatted="$(gofmt -l .)"
if [ -n "$unformatted" ]; then
  echo "gofmt found unformatted files:" >&2
  echo "$unformatted" >&2
  exit 1
fi

step "go build ./... (CGO_ENABLED=0)"
go build ./...

step "go vet ./..."
go vet ./...

if command -v staticcheck >/dev/null 2>&1; then
  step "staticcheck ./..."
  staticcheck ./...
else
  skip_or_fail staticcheck
fi

if command -v govulncheck >/dev/null 2>&1; then
  step "govulncheck ./..."
  govulncheck ./...
else
  skip_or_fail govulncheck
fi

step "go test ./... (CGO_ENABLED=0)"
go test ./...

# Calendar gate (CAL-01): internal/calendar loads and validates every YAML
# file under data/calendarios/ — mandatory weekly rule (Saturdays and
# Sundays are the calendar's job, not the engine's), motive and official
# URL on every day, real dates, no duplicates, no day repeated onto the
# weekend. The test reads the files; the package itself stays pure (no os
# import outside _test.go).
step "calendars — load and validate data/calendarios/ (CAL-01)"
# One entry point: the script delegates to the Go validator, so the rule lives
# in one place and the Makefile target, the docs and this gate agree.
bash scripts/check-calendars.sh

step "arquitectura — ARCH-01 import rules as tests (internal/arch)"
# -count=1: the analyser reads module sources the go test cache does not track
# as build inputs, so a cached PASS could hide a violation in another package.
go test -count=1 ./internal/arch/

step "golden — readable output at 100 and 60 columns, color/no-color, UTF-8/ASCII (CORE-01 T6)"
# -count=1: the goldens pin byte-exact renders; a cached run could hide a
# rendering change in code the cache does not track as an input.
go test -count=1 ./internal/output/ -run TestReadableGolden

step "golden — deadline command readable, 100/60/52 columns, color/no-color, UTF-8/ASCII, and the --json envelope (CMD-01 T6)"
go test -count=1 ./internal/cli/ -run TestDeadlineGolden

step "esquema — goldens del contrato JSON validados contra schemas/ (REF-01 T4, CMD-01b T5, CMD-02a T4, CORE-01)"
go test -count=1 ./internal/output/ -run 'TestGoldenValidatesAgainstSchemas|TestPopulatedEnvelopeValidatesAgainstSchema'

step "ancho — deadline page fits 40 to 140 columns in cells (CMD-01 T6 on the AGENTS width rule)"
go test -count=1 ./internal/cli/ -run TestDeadlineRenderFitsEveryWidth

step "ancho — readable output fits 40 to 140 columns in cells (CORE-01 T6)"
go test -count=1 ./internal/output/ -run 'TestReadableOutputFitsEveryWidth|TestPiecesFitEveryWidth'

step "plazos — reference cases in testdata/plazos/ against the engine (PLZ-01)"
# The 37 reference cases are the hard gate of AGENTS.md §5.1: one test file
# runs them all; without them there is no deadline anyone may trust.
go test -count=1 ./internal/plazos/

step "golden — calendar command readable, 100/60/52 columns, color/no-color, UTF-8/ASCII, and the --json envelope (CMD-01b T5)"
# -count=1: the goldens pin byte-exact renders; a cached run could hide a
# rendering change in code the cache does not track as an input.
go test -count=1 ./internal/cli/ -run TestCalendarGolden

step "calendar width — calendar page fits 40 to 140 columns in cells (CMD-01b T5 on the AGENTS width rule)"
go test -count=1 ./internal/cli/ -run TestCalendarRenderFitsEveryWidth

step "golden — data commands readable, 100/60/52 columns, color/no-color, UTF-8/ASCII, and the --json envelope (CMD-02a T5)"
# -count=1: the goldens pin byte-exact renders; a cached run could hide a
# rendering change in code the cache does not track as an input.
go test -count=1 ./internal/cli/ -run TestDataGolden

step "data width — data pages fit 40 to 140 columns in cells (CMD-02a T5 on the AGENTS width rule)"
go test -count=1 ./internal/cli/ -run TestDataRenderFitsEveryWidth

echo "PENDIENTE checks not implemented yet (this list is expected to shrink)"
echo "PENDIENTE: cli-spec — docs/cli-spec.md checked against the binary (CMD-01 leaves it open; tramites docs spec --check)."

echo "==> check: OK (green over the checks that exist; the PENDIENTE block above is not green over anything)"
