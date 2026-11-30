package cli

import (
	"os"
	"strings"

	"github.com/charmbracelet/x/term"

	"github.com/aam9063/tramites-cli/internal/output"
)

// The §5.2 dressing: how wide the line may run, whether colour is
// allowed (NO_COLOR decides), and whether the locale forces the ASCII
// substitutes (a LANG like C means no UTF-8 symbols). Rendering never
// auto-detects colour itself; that stays the caller's decision, made
// here out of the environment and not per terminal quirk.

// defaultWidth is the line width when nothing answers for the terminal
// (a pipe, CI or an agent): the width the golden files pin.
const defaultWidth = 100

// minWidth is the narrowest usable width (§5.2: the contract is measured
// from 40 columns up); a smaller reported terminal clamps to it. 140 is
// the widest.
const (
	minWidth = 40
	maxWidth = 140
)

// Mode returns the dressing of the current run: the terminal width when
// one answers for stdout, else the default, colour when NO_COLOR is
// absent, and ASCII when the locale pins a non-UTF-8 charset.
func Mode() output.Mode {
	m := output.Mode{
		Width: defaultWidth,
		Color: output.DetectColor(),
		ASCII: asciiLocale(),
	}
	if f, ok := output.Stdout.(*os.File); ok {
		if w, _, err := term.GetSize(f.Fd()); err == nil && w > 0 {
			switch {
			case w < minWidth:
				m.Width = minWidth
			case w > maxWidth:
				m.Width = maxWidth
			default:
				m.Width = w
			}
		}
	}
	return m
}

// asciiLocale reports whether the locale demands the ASCII substitutes:
// whenever one of the charset variables is pinned and none of the pinned
// ones says UTF-8. Nothing pinned at all (plain Git Bash on Windows,
// cron) keeps the UTF-8 symbols, because "invented" accented words are
// the product's language and a hard ASCII conversion loses them.
func asciiLocale() bool {
	pinned := false
	for _, k := range []string{"LC_ALL", "LC_MESSAGES", "LC_CTYPE", "LANG"} {
		v, ok := os.LookupEnv(k)
		if !ok || v == "" {
			continue
		}
		pinned = true
		if strings.Contains(strings.ToUpper(v), "UTF") {
			return false
		}
	}
	return pinned
}
