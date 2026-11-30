#!/usr/bin/env bash
# check-calendars.sh — structural gate for data/calendarios/ (AGENTS.md §5.1
# and §9): every transcribed day must have a valid date, a motivo and its
# official URL, and no duplicates.
#
# While SPIKE-03 has not transcribed calendars yet, data/calendarios/ is
# empty and this gate has nothing to validate: it prints PENDIENTE (with the
# task that brings the data) and exits 0, exactly like the PENDIENTE block of
# scripts/check.sh. It never pretends a calendar is validated.
#
# Expected to shrink: once YAML files exist, the full structural validator
# arrives with the CAL-* tasks and this early-exit path disappears.
#
# Runs on Linux, macOS and Git Bash on Windows. Offline.
set -euo pipefail

# Always run from the repository root, whatever the caller's cwd is.
cd "$(dirname "$0")/.."

calendars_dir="data/calendarios"

if [ ! -d "$calendars_dir" ] || [ -z "$(find "$calendars_dir" -type f -name '*.yaml' 2>/dev/null)" ]; then
  echo "PENDIENTE: validación de calendarios — data/calendarios/ has no YAML files yet; nothing to validate."
  echo "PENDIENTE: the official non-business days arrive with SPIKE-03; the full validator with CAL-*."
  exit 0
fi

files="$(find "$calendars_dir" -type f -name '*.yaml' | wc -l | tr -d '[:space:]')"
echo "PENDIENTE: validación de calendarios — ${files} YAML file(s) found in ${calendars_dir}/ but the structural validator (valid date, motivo, official URL, no duplicates) arrives with the CAL-* tasks."
exit 0
