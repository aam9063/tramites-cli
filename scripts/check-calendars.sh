#!/usr/bin/env bash
# check-calendars.sh — gate for data/calendarios/ (AGENTS.md §5.1 and §9):
# every transcribed day must have a valid date, a motive and its official URL,
# without duplicates, and every calendar must declare its weekly rule.
#
# The rule lives in exactly one place: the Go validator in internal/calendar
# (CAL-01). This script is the stable entry point that docs, the Makefile and
# CI already call, so it delegates instead of reimplementing a second parser in
# shell — two validators would eventually disagree, and the one that disagrees
# would be the one nobody reads.
#
# Without calendars the gate used to print PENDIENTE; now that data exists, a
# broken calendar is a real failure.
#
# Runs on Linux, macOS and Git Bash on Windows. Offline.
set -euo pipefail

# Always run from the repository root, whatever the caller's cwd is.
cd "$(dirname "$0")/.."

calendars_dir="data/calendarios"

if ! compgen -G "${calendars_dir}/*/*.yaml" > /dev/null; then
    echo "PENDIENTE: no calendars in ${calendars_dir}/ yet; nothing to validate."
    exit 0
fi

echo "validating every calendar in ${calendars_dir}/ with internal/calendar (CAL-01)"
# The whole package, with no -run filter on purpose: a name pattern turns the
# gate into a no-op the day somebody renames a test, and it would keep printing
# that it is validating. The package is small and fast.
CGO_ENABLED=0 go test -count=1 ./internal/calendar/
