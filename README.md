# tramites-cli

Local-first CLI that, over bulk-downloaded official Spanish public data,
answers three questions about administrative procedures: **what** a procedure
is (the official SIA catalog), **where** it is filed (offices and units of
DIR3), and **when** its deadline expires (computing against official
non-business-day calendars, explained step by step).

![tramites-cli banner](assets/banner/banner.png)

Read-only by design: nothing is filed and nothing is signed. The project is
independent, is not affiliated with any public administration, and is not
legal advice.

## Status

Repository skeleton (task `OPS-01`). The only entry point is the `tramites`
root command, whose behaviour is printing its help:

```sh
make build
./bin/tramites
```

No local snapshot (the SIA and DIR3 databases) has been built yet and no deadline
rule is implemented yet. The trimmed DIR3 fixtures in `testdata/dir3/` are static
copies for tests, not a data snapshot.
`make check` runs every existing check and prints the not-yet-implemented
ones as `PENDIENTE` with the backlog task that brings each one.

## Requirements

- Go 1.26 (`CGO_ENABLED=0`; no cgo, no SQLite bindings).

## Install

A published release does not exist yet. When it does
(REL-01): `curl -fsSL https://raw.githubusercontent.com/aam9063/tramites-cli/dev/install.sh | sh`

## License

MIT for the source code; see [LICENSE](LICENSE). The served public data keeps
the attribution its sources require. See [AGENTS.md](AGENTS.md) for the
operating manual (in Spanish).

## Credits

The banner in `assets/banner/banner.png` is original artwork for this project,
provided by its owner on 2026-11-30. It contains no official shields, logos or
institutional colours, and it is covered by the same MIT licence as the code.
The terminal version is rendered from it with `tools/img2blocks.go`.
