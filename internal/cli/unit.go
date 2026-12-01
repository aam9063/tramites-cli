package cli

import (
	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// NewUnitCommand builds the `unit` command group (docs/ARRANQUE.md §5.1,
// UNIT-01): `unit show <dir3>` serves one organic unit as the DIR3 listing
// transcribes it, `unit tree <dir3>` adds its hierarchy from the root down.
// An English help like the sibling commands', typed failures classified by
// internal/errs (§6.3), and every behaviour in internal/app (ARCH-01): the
// commands wire the argument and the output, they walk nothing.
func NewUnitCommand() *cobra.Command {
	c := &cobra.Command{
		Use:   "unit",
		Short: "Show one organic unit of DIR3 and its place in the hierarchy",
		Long: `Show one organic unit of the local DIR3 snapshot, by its identifier:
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
legal advice.`,
		Args: cobra.NoArgs,
		RunE: func(cmd *cobra.Command, args []string) error {
			return cmd.Help()
		},
	}
	c.AddCommand(NewUnitShowCommand())
	c.AddCommand(NewUnitTreeCommand())
	return c
}

// The two unit commands differ in their name, their help text and whether the
// hierarchy travels with the answer; everything else is one path, so it is
// written once and cannot drift (native review R2-001).
const unitShowLong = `Show one organic unit of the local DIR3 snapshot: the identifier (C_ID_UD_
ORGANICA), the denomination (C_DNM_UD_ORGANICA) and the columns the listing
transcribes verbatim — level, administration, entity type, state, the
official-since date and the tax id — plus the units the record names as its
superior, its principal and its EDP principal.

The unit is read by identifier from the snapshot, never searched for. A unit
the snapshot does not hold is a not_found error (exit code 4), never a guess.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.`

const unitTreeLong = `Show one organic unit of the local DIR3 snapshot with its hierarchy: from
the root down to the unit, one step per row, every step with the identifier
and the denomination the record carries.

A step whose record is not in this snapshot is marked as absent and keeps the
name its child declared: the hierarchy is stated honestly, never filled in
with what the data does not carry.

It is an independent project, not affiliated with any Administration,
and it is not legal advice.`

// NewUnitShowCommand builds `unit show <dir3>`: one unit of the local snapshot,
// read by identifier (no search).
func NewUnitShowCommand() *cobra.Command {
	return newUnitCommand("show <dir3>",
		"Show one organic unit as the DIR3 listing transcribes it",
		unitShowLong, false)
}

// NewUnitTreeCommand builds `unit tree <dir3>`: the same page plus the hierarchy
// from the root down to the unit.
func NewUnitTreeCommand() *cobra.Command {
	return newUnitCommand("tree <dir3>",
		"Show one organic unit with its hierarchy from the root down",
		unitTreeLong, true)
}

// newUnitCommand builds one of the two: the only difference between them is
// whether the hierarchy travels with the answer.
func newUnitCommand(use, short, long string, withTree bool) *cobra.Command {
	c := &cobra.Command{
		Use:   use,
		Short: short,
		Long:  long,
		Args:  cobra.ExactArgs(1),
		// The typed failures carry their own diagnostic and exit code
		// (§6.3); cobra's default "Error:" echo and usage block would
		// repeat what output.Diagnostic already prints — the same choice
		// the deadline, calendar and data commands made.
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, _ := cmd.Flags().GetBool("json")
			res, err := app.Unit(app.UnitInput{Dir3: args[0], WithTree: withTree})
			if err != nil {
				return err // typed: output.Exit stamps the §6.3 envelope and code
			}
			if jsonMode {
				return output.Envelope(output.Stdout, res.Envelope())
			}
			return output.Page(output.Stdout, renderUnit(res, Mode()))
		},
	}
	return c
}
