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

# Calendar gate: the script validates data/calendarios/ once calendars exist
# (SPIKE-03) and, while they do not, prints its own PENDIENTE line and exits 0.
step "calendars (data/calendarios/)"
bash scripts/check-calendars.sh

step "arquitectura — ARCH-01 import rules as tests (internal/arch)"
# -count=1: the analyser reads module sources the go test cache does not track
# as build inputs, so a cached PASS could hide a violation in another package.
go test -count=1 ./internal/arch/

step "PENDIENTE checks not implemented yet (this list is expected to shrink)"
echo "PENDIENTE: plazos — reference cases in testdata/plazos/ vs the engine (SPIKE-04 transcribes; PLZ-* consume)."
echo "PENDIENTE: golden — readable output golden files at 100 and 60 columns, color and ASCII (CORE-01 T6; the JSON envelope golden at testdata/render/ and schemas/ already ship as tests)."
echo "PENDIENTE: ancho — readable output must fit 40 to 140 columns (CORE-01)."
echo "PENDIENTE: cli-spec — docs/cli-spec.md checked against the binary (CORE-01; tramites docs spec --check)."

echo "==> check: OK (green over the checks that exist; the PENDIENTE block above is not green over anything)"
