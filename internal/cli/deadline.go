package cli

import (
	"github.com/aam9063/tramites-cli/internal/app"
	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
)

// NewDeadlineCommand builds the `deadline` command (docs/ARRANQUE.md
// §5.1): the flags of §5.1, an English help, and every failure classified
// through internal/errs so the exit codes of §6.3 are the ones that come
// out. The command itself computes nothing: internal/app owns the use
// case (CMD-01 task rules; ARCH-01).
func NewDeadlineCommand() *cobra.Command {
	var (
		from             string
		amount           int
		unit             string
		assumeNoHolidays bool
	)
	c := &cobra.Command{
		Use:   "deadline",
		Short: "Compute an administrative deadline and explain every step of the count",
		Long: `Compute an administrative deadline against the official non-working-day
calendars compiled into the binary, and explain every step of the count:
the rule applied, the day it starts on, every skipped day with its motive
and source, and the deadline.

The date in --from is the date of the notification (art. 30.3 of Ley
39/2015): the count starts on the day after it.

The result is orientative: what the notification and the organ say prevails,
and this is not legal advice.`,
		Args: cobra.NoArgs,
		// The typed failures carry their own diagnostic and exit code
		// (§6.3); cobra's default "Error:" echo and usage block would
		// repeat what output.Diagnostic already prints.
		SilenceUsage:  true,
		SilenceErrors: true,
		RunE: func(cmd *cobra.Command, args []string) error {
			jsonMode, _ := cmd.Flags().GetBool("json")
			scopes, _ := cmd.Flags().GetStringSlice("scope")
			extra, _ := cmd.Flags().GetStringSlice("extra-inhabil")
			res, err := app.Deadline(app.DeadlineInput{
				From:             from,
				Amount:           amount,
				Unit:             unit,
				Scopes:           scopes,
				ExtraNonWorking:  extra,
				AssumeNoHolidays: assumeNoHolidays,
			})
			if err != nil {
				return err // typed: output.Exit stamps the §6.3 envelope and code
			}
			if jsonMode {
				return output.Envelope(output.Stdout, res.Envelope())
			}
			return output.Page(output.Stdout, renderDeadline(res, Mode()))
		},
	}
	c.Flags().StringVar(&from, "from", "", "civil date YYYY-MM-DD of the notification that starts the deadline (art. 30.3: the count starts on the day after it)")
	c.Flags().IntVar(&amount, "amount", 0, "units to count, at least 1")
	c.Flags().StringVar(&unit, "unit", "", `how the deadline is measured: business_days, calendar_days, months, years, hours (the engine's own names business_day, natural_day, month, year, hour are translated at this boundary; "hours" is refused for now, because art. 30.1 counts hours from the hour and minute of the notification and this command carries a date only)`)
	c.Flags().StringSlice("scope", nil, "territory or territories, comma-separated: state, region:AN, region:AR, region:AS — the ones transcribed today (one territory: only its calendar answers; two: the first is the interested party's and the second the organ seat's, and a day working on one side and non-working on the other is non-working in any case, art. 30.6)")
	c.Flags().StringSlice("extra-inhabil", nil, "extra non-working dates the user adds, YYYY-MM-DD, comma-separated (marked as user-added in the output, never as official data)")
	c.Flags().BoolVar(&assumeNoHolidays, "assume-no-holidays", false, "emergency exit (docs/plazos.md §3.6): with it the count takes no verdict from any official calendar — only Saturdays and Sundays are non-working and no declared holiday is subtracted, whatever is transcribed — and the deadline is marked provisional on the page and in the JSON, with its calendar_assumed warning; without it a missing calendar stays a calendar_missing refusal")
	_ = c.MarkFlagRequired("from")
	_ = c.MarkFlagRequired("amount")
	_ = c.MarkFlagRequired("unit")
	_ = c.MarkFlagRequired("scope")
	return c
}
