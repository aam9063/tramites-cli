# Changelog

All notable changes to this project will be documented in this file.

The format is based on [Keep a Changelog](https://keepachangelog.com/en/1.1.0/),
and this project adheres to [Semantic Versioning](https://semver.org/spec/v2.0.0.html).

## [Unreleased]

### Added

- Project skeleton (OPS-01): Go module, `tramites` CLI entry point that prints
  help, empty internal packages with ownership doc comments, Makefile,
  `scripts/check.sh` quality gate (runs what exists, reports what does not as
  `PENDIENTE`), review-gate and installer test scripts, CI and release
  workflows, GoReleaser config and one-line installer.
