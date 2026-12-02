# Referencia de la CLI

<!-- Generado por `tramites docs spec`. No lo edites a mano: regenéralo y
comprueba con `tramites docs spec --check` (AGENTS.md, tabla de restricciones
duras). -->

Este documento describe la superficie del binario `tramites` tal como la
expone su árbol de comandos: qué comandos hay, qué flags acepta cada uno,
cuáles son obligatorios y qué texto de ayuda sirve cada uno.

Se genera, no se escribe a mano: `tramites docs spec` lo imprime y
`tramites docs spec --check` comprueba que este fichero coincide con el
binario, de modo que un comando que cambie sin que cambie este documento
pone el CI en rojo.

No aparecen aquí `-h`/`--help` ni los comandos `help` y `completion`: los
añade el framework de comandos a todas las invocaciones y no son superficie
del producto. Tampoco hay versión ni fecha: cambiarían el documento en cada
release y el gate dejaría de decir nada.

`--json` no aplica a este comando: la salida es un documento de texto, así
que `tramites docs spec --json` responde con el sobre de error de uso
(docs/ARRANQUE.md §6.3).

## `tramites`

Spanish administrative procedures (SIA/DIR3) and deadline calculator,
local-first

tramites-cli answers three questions about Spanish administrative
procedures, from local official data:

what Which procedure it is (official SIA catalog).
where Where it is filed (offices and units of DIR3).
when When its deadline expires (computing against official
non-business-day calendars, explained step by step).

Read-only by design: nothing is filed, nothing is signed. It is an independent
project, not affiliated with any public administration, and it is not legal
advice.

**Uso**

- `tramites [flags]`
- `tramites [command]`

**Comandos**

- `calendar` — List the non-working days of one year and territory from the
  compiled official calendars
- `data` — Download and report the local snapshot of the official bulk data
  (DIR3)
- `deadline` — Compute an administrative deadline and explain every step of the
  count
- `docs` — Reference documentation generated from this binary
- `mcp` — Serve the read-only tools over MCP (stdio)
- `unit` — Show one organic unit of DIR3 and its place in the hierarchy

**Flags**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites calendar`

List the non-working days of one year and territory from the compiled official
calendars

List every non-working day of one civil year and territory, read from
the official calendars compiled into the binary: every declared holiday
with the transcribed text of the resolution, every Saturday and Sunday
under the calendar's weekly rule, and — with two territories — every
art. 30.6 conflict, each day with its motive and source.

A year or territory whose calendar is not transcribed is a
calendar_missing error (exit code 4): the days are never guessed.

The readable page groups the year by month; --json serves the same days
in the wire envelope with schema_version 2 and this command's payload at
the top level (docs/ARRANQUE.md §6.1).

It is an independent project, not affiliated with any Administration,
and it is not legal advice.

**Uso**

- `tramites calendar [flags]`

**Flags**

- `--assume-no-holidays` — refused here: this view lists the transcribed
  official non-working days, and under the flag there would be nothing official
  to list (deadline --assume-no-holidays computes one deadline without the
  declared holidays, marked provisional)
- `--scope strings` (obligatoria) — territory or territories, comma-separated:
  state, region:AN, region:AR, region:AS — the ones transcribed today (one
  territory: only its calendar answers; two: the first is the interested party's
  and the second the organ seat's, and a day working on one side and non-working
  on the other is non-working in any case, art. 30.6)
- `--year int` (obligatoria) — civil year to list (for example --year 2027); the
  transcribed calendars are the ones under data/calendarios/, and a year none
  covers is a calendar_missing error, never an empty list

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites data`

Download and report the local snapshot of the official bulk data (DIR3)

Download the official bulk data into a local snapshot and report its state:
when the snapshot was taken, what it holds and how old it is.

The download touches the source read-only and at most once a day (--force
overrules it), with the courtesy the source asks for: one file at a time,
an honest User-Agent, and no silent retries. Nothing is filed, nothing is
signed, and it is not legal advice.

**Uso**

- `tramites data [flags]`
- `tramites data [command]`

**Comandos**

- `status` — Report when the snapshot was taken, what it holds and how old it is
- `update` — Download the recorded bulk distributions into the local snapshot
  (DIR3)

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites data status`

Report when the snapshot was taken, what it holds and how old it is

Report the state of the local snapshot: the day it was taken, the records it
holds (units, UGEPs and services of DIR3 today) and how old it is. A
snapshot more than 31 days old is warned about in the output — the
warning suggests a refresh, it never blocks a query.

Without a snapshot the command fails with data_missing (exit code 4) and
names tramites data update as the fix.

**Uso**

- `tramites data status [flags]`

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites data update`

Download the recorded bulk distributions into the local snapshot (DIR3)

Download every recorded bulk distribution of DIR3 (organic units, UGEPs and
the service catalog today) into the local SQLite snapshot. The download is
courteous: one file at a time, an honest User-Agent, no silent retries.
Everything lands in one transaction, so a download that fails leaves the
previous snapshot untouched.

The snapshot is refreshed at most once a day; --force forces the download.
Run tramites data status to see when this snapshot was taken, what it
holds and how old it is.

Read-only by design: nothing is filed, nothing is signed, and it is not
legal advice.

**Uso**

- `tramites data update [flags]`

**Flags**

- `--force` — download even when the snapshot was already updated today (the
  courtesy rule of the source is at most one download a day between updates)

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites deadline`

Compute an administrative deadline and explain every step of the count

Compute an administrative deadline against the official non-working-day
calendars compiled into the binary, and explain every step of the count:
the rule applied, the day it starts on, every skipped day with its motive
and source, and the deadline.

The date in --from is the date of the notification (art. 30.3 of Ley
39/2015): the count starts on the day after it.

The result is orientative: what the notification and the organ say prevails,
and this is not legal advice.

**Uso**

- `tramites deadline [flags]`

**Flags**

- `--amount int` (obligatoria) — units to count, at least 1
- `--assume-no-holidays` — emergency exit (docs/plazos.md §3.6): with it the
  count takes no verdict from any official calendar — only Saturdays and Sundays
  are non-working and no declared holiday is subtracted, whatever is transcribed
  — and the deadline is marked provisional on the page and in the JSON, with its
  calendar_assumed warning; without it a missing calendar stays a
  calendar_missing refusal
- `--extra-inhabil strings` — extra non-working dates the user adds, YYYY-MM-DD,
  comma-separated (marked as user-added in the output, never as official data)
- `--from string` (obligatoria) — civil date YYYY-MM-DD of the notification that
  starts the deadline (art. 30.3: the count starts on the day after it)
- `--scope strings` (obligatoria) — territory or territories, comma-separated:
  state, region:AN, region:AR, region:AS — the ones transcribed today (one
  territory: only its calendar answers; two: the first is the interested party's
  and the second the organ seat's, and a day working on one side and non-working
  on the other is non-working in any case, art. 30.6)
- `--unit string` (obligatoria) — how the deadline is measured: business_days,
  calendar_days, months, years, hours (the engine's own names business_day,
  natural_day, month, year, hour are translated at this boundary; "hours" is
  refused for now, because art. 30.1 counts hours from the hour and minute of
  the notification and this command carries a date only)

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites docs`

Reference documentation generated from this binary

Reference documentation generated from the command tree of this binary,
not written by hand: the document describes the commands, the flags each
one accepts, which of them are required and the help text each one serves.

Because it is generated, a command that changes without the document
changing is a red gate — docs/cli-spec.md is compared against the binary.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.

**Uso**

- `tramites docs [flags]`
- `tramites docs [command]`

**Comandos**

- `spec` — Print the CLI reference document (docs/cli-spec.md) generated from
  this binary

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites docs spec`

Print the CLI reference document (docs/cli-spec.md) generated from this binary

Print the CLI reference document generated from the command tree of the
binary that runs this command, so the document can never describe a
different binary: every command, subcommand, flag, required flag, default
value and help text of the product comes out of the tree itself.

The document is canonical: the same tree prints the same bytes. Redirect it
to regenerate docs/cli-spec.md, and run tramites docs spec --check to compare
the checked-in file with the binary without rewriting it: the check reports the
first line that stops matching and fails with spec_outdated, exit code 8, so a
command that changes without the document changing turns the gate red.

It leaves out the commands and the flags the command framework adds on its
own (help, completion, -h/--help) and says so in its header: they are not
surface of this product. It carries no version and no date, so it only
changes when the commands change.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.

**Uso**

- `tramites docs spec [flags]`

**Flags**

- `--check` — compare the document with the file instead of printing it, and
  fail with spec_outdated (exit code 8) when they differ
- `--file string` (predeterminado: docs/cli-spec.md) — path of the document
  --check compares; alone, without --check, it is a usage error

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites mcp`

Serve the read-only tools over MCP (stdio)

Serve the local reference over the Model Context Protocol, on stdin and
stdout, with no port and no token: point a client at "tramites mcp" and it
discovers the tools by itself.

Every tool answers with the same JSON the equivalent --json command serves, and
nothing here writes: no tool files, signs or changes anything, and the snapshot
download is not exposed — it is a decision for the person, taken in the CLI.

The tools arrive with the use cases they mirror: this build serves the server
and its registry, and the business tools land as their commands do.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.

**Uso**

- `tramites mcp [flags]`

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites unit`

Show one organic unit of DIR3 and its place in the hierarchy

Show one organic unit of the local DIR3 snapshot, by its identifier:
the denomination and the columns the listing transcribes (level,
administration, entity type, state, official-since date, tax id), plus the
units this record names as its superior, its principal and its EDP principal.

unit show <dir3> serves the record; unit tree <dir3> adds the hierarchy
from the root down to the unit, one step per row. A step whose record is
not in the snapshot is marked as absent and keeps the name its child
declared: a gap is stated, never filled.

Without a snapshot the commands fail with data_missing (exit code 4), and a
unit the snapshot does not hold is not_found (exit code 4): the identifier is
never guessed. --json serves the same answer as one JSON envelope.

Read-only by design: nothing is filed, nothing is signed, and it is not
legal advice.

**Uso**

- `tramites unit [flags]`
- `tramites unit [command]`

**Comandos**

- `show` — Show one organic unit as the DIR3 listing transcribes it
- `tree` — Show one organic unit with its hierarchy from the root down

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites unit show`

Show one organic unit as the DIR3 listing transcribes it

Show one organic unit of the local DIR3 snapshot: the identifier (C_ID_UD_
ORGANICA), the denomination (C_DNM_UD_ORGANICA) and the columns the listing
transcribes verbatim — level, administration, entity type, state, the
official-since date and the tax id — plus the units the record names as its
superior, its principal and its EDP principal.

The unit is read by identifier from the snapshot, never searched for. A unit
the snapshot does not hold is a not_found error (exit code 4), never a guess.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.

**Uso**

- `tramites unit show <dir3> [flags]`

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

## `tramites unit tree`

Show one organic unit with its hierarchy from the root down

Show one organic unit of the local DIR3 snapshot with its hierarchy: from
the root down to the unit, one step per row, every step with the identifier
and the denomination the record carries.

A step whose record is not in this snapshot is marked as absent and keeps the
name its child declared: the hierarchy is stated honestly, never filled in
with what the data does not carry.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.

**Uso**

- `tramites unit tree <dir3> [flags]`

**Flags globales**

- `--json` — print one JSON value (success or error envelope) instead of
  readable text

