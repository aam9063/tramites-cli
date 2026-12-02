package cli

import (
	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/errs"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// NewCalendarCommand builds the `calendar` command (docs/ARRANQUE.md
// §5.1): a civil year, one or two territories, an English help like its
// sibling deadline's, and every failure classified through internal/errs
// so the exit codes of §6.3 are the ones that come out. The command
// itself walks nothing: internal/app owns the use case (CMD-01b task
// rules; ARCH-01).
func NewCalendarCommand() *cobra.Command {
	var (
		year    int
		refused bool
	)
	c := &cobra.Command{
		Use:   "calendar",
		Short: "List the non-working days of one year and territory from the compiled official calendars",
		Long: `List every non-working day of one civil year and territory, read from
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
and it is not legal advice.`,
		Args: cobra.NoArgs,
		// The typed failures carry their own diagnostic and exit code
		// (§6.3); cobra's default "Error:" echo and usage block would
		// repeat what output.Diagnostic already prints — the same choice
		// the deadline command made.
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, _ := cmd.Flags().GetBool("json")
			scopes, _ := cmd.Flags().GetStringSlice("scope")
			if refused {
				// REF-08 (T5b): the flag computes nothing in this view. The
				// calendar lists the transcribed official non-working days;
				// under the flag's weekends-only count there would be
				// nothing official to list, and the typed usage error says
				// so (§6.3, exit 2).
				return errs.Usage(
					"calendar does not accept --assume-no-holidays: this view lists the transcribed official non-working days, so under the flag's weekends-only count there would be nothing official to list.",
					"Compute a deadline instead: deadline --assume-no-holidays counts only Saturdays and Sundays and marks the result provisional.")
			}
			res, err := app.Calendar(app.CalendarInput{
				Year:   year,
				Scopes: scopes,
			})
			if err != nil {
				return err // typed: output.Exit stamps the §6.3 envelope and code
			}
			if jsonMode {
				return output.Envelope(output.Stdout, res.Envelope())
			}
			return output.Page(output.Stdout, renderCalendar(res, Mode()))
		},
	}
	c.Flags().IntVar(&year, "year", 0, "civil year to list (for example --year 2027); the transcribed calendars are the ones under data/calendarios/, and a year none covers is a calendar_missing error, never an empty list")
	c.Flags().StringSlice("scope", nil, "territory or territories, comma-separated: state, region:AN, region:AR, region:AS — the ones transcribed today (one territory: only its calendar answers; two: the first is the interested party's and the second the organ seat's, and a day working on one side and non-working on the other is non-working in any case, art. 30.6)")
	c.Flags().BoolVar(&refused, "assume-no-holidays", false, "refused here: this view lists the transcribed official non-working days, and under the flag there would be nothing official to list (deadline --assume-no-holidays computes one deadline without the declared holidays, marked provisional)")
	_ = c.MarkFlagRequired("year")
	_ = c.MarkFlagRequired("scope")
	return c
}
