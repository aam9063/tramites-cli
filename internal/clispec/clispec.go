// Package clispec renders the command surface of the tramites binary as the
// reference document docs/cli-spec.md (docs/ARRANQUE.md:582). The document is
// derived from the cobra tree and never written by hand: a command that changes
// without the document changing turns the CI gate red (AGENTS.md:137,
// scripts/check.sh).
//
// Only what the tree can answer goes in: commands, flags, their type, whether
// they are required, their default and the help text they serve. No version and
// no date: both would change the document on every release and the gate would
// stop saying anything.
package clispec

import (
	"fmt"
	"sort"
	"strings"

	"github.com/aam9063/tramites-cli/internal/output"
	"github.com/spf13/cobra"
	"github.com/spf13/pflag"
)

// docWidth is the cell width no line of the document exceeds. It is fixed and
// not taken from the terminal: the document has one canonical form, the one
// docs/cli-spec.md is compared against.
const docWidth = 80

// frameworkCommands and frameworkFlags are what the command framework adds on
// its own to every invocation. They are not surface of this product, so the
// document names them as excluded in its header instead of listing them.
var (
	frameworkCommands = map[string]bool{"help": true, "completion": true}
	frameworkFlags    = map[string]bool{"help": true}
)

// header is the fixed prose of the document. It is a constant, not a template,
// so the whole document is a pure function of the tree.
const header = "# Referencia de la CLI\n" +
	"\n" +
	"<!-- Generado por `tramites docs spec`. No lo edites a mano: regenéralo y\n" +
	"comprueba con `tramites docs spec --check` (AGENTS.md, tabla de restricciones\n" +
	"duras). -->\n" +
	"\n" +
	"Este documento describe la superficie del binario `tramites` tal como la\n" +
	"expone su árbol de comandos: qué comandos hay, qué flags acepta cada uno,\n" +
	"cuáles son obligatorios y qué texto de ayuda sirve cada uno.\n" +
	"\n" +
	"Se genera, no se escribe a mano: `tramites docs spec` lo imprime y\n" +
	"`tramites docs spec --check` comprueba que este fichero coincide con el\n" +
	"binario, de modo que un comando que cambie sin que cambie este documento\n" +
	"pone el CI en rojo.\n" +
	"\n" +
	"No aparecen aquí `-h`/`--help` ni los comandos `help` y `completion`: los\n" +
	"añade el framework de comandos a todas las invocaciones y no son superficie\n" +
	"del producto. Tampoco hay versión ni fecha: cambiarían el documento en cada\n" +
	"release y el gate dejaría de decir nada.\n" +
	"\n" +
	"`--json` no aplica a este comando: la salida es un documento de texto, así\n" +
	"que `tramites docs spec --json` responde con el sobre de error de uso\n" +
	"(docs/ARRANQUE.md §6.3).\n" +
	"\n"

// Render returns the whole document for root's tree.
func Render(root *cobra.Command) []byte {
	var b strings.Builder
	b.WriteString(header)
	for _, c := range walk(root) {
		writeCommand(&b, c)
	}
	return []byte(b.String())
}

// walk lists root and every product command under it, pre-order.
func walk(root *cobra.Command) []*cobra.Command {
	out := []*cobra.Command{root}
	return append(out, descend(root)...)
}

func descend(c *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, child := range productCommands(c) {
		out = append(out, child)
		out = append(out, descend(child)...)
	}
	return out
}

// productCommands returns the visible children in name order, whatever order
// they were registered in, so the document never depends on wiring order.
func productCommands(c *cobra.Command) []*cobra.Command {
	var out []*cobra.Command
	for _, child := range c.Commands() {
		if frameworkCommands[child.Name()] {
			continue
		}
		out = append(out, child)
	}
	sort.Slice(out, func(i, j int) bool { return out[i].Name() < out[j].Name() })
	return out
}

func writeCommand(b *strings.Builder, c *cobra.Command) {
	fmt.Fprintf(b, "## `%s`\n\n", c.CommandPath())
	writeParagraph(b, c.Short)
	if c.Long != "" && c.Long != c.Short {
		writeParagraph(b, c.Long)
	}

	writeSection(b, "Uso", quoted(useLines(c)))

	var children []string
	for _, child := range productCommands(c) {
		children = append(children, bulletWithSummary(child.Name(), child.Short))
	}
	writeSection(b, "Comandos", children)

	var own []string
	for _, f := range collect(c.NonInheritedFlags()) {
		own = append(own, flagItem(f))
	}
	writeSection(b, "Flags", own)

	var inherited []string
	for _, f := range collect(c.InheritedFlags()) {
		inherited = append(inherited, flagItem(f))
	}
	writeSection(b, "Flags globales", inherited)
}

// writeParagraph prints one wrapped paragraph followed by a blank line.
func writeParagraph(b *strings.Builder, text string) {
	if text == "" {
		return
	}
	for _, line := range output.Wrap(text, docWidth) {
		b.WriteString(line)
		b.WriteString("\n")
	}
	b.WriteString("\n")
}

// writeSection prints a titled list of items, each wrapped with a hanging
// indent so a long description stays under docWidth. An empty list prints
// nothing at all: no empty heading.
func writeSection(b *strings.Builder, title string, items []string) {
	if len(items) == 0 {
		return
	}
	fmt.Fprintf(b, "**%s**\n\n", title)
	for _, item := range items {
		lines := output.Wrap(item, docWidth-2)
		fmt.Fprintf(b, "- %s\n", lines[0])
		for _, extra := range lines[1:] {
			if extra == "" {
				b.WriteString("  \n")
				continue
			}
			fmt.Fprintf(b, "  %s\n", extra)
		}
	}
	b.WriteString("\n")
}

// useLines is the usage of a command derived from the tree alone. cobra's own
// UseLine depends on the command having run -- before Execute it has not merged
// the persistent flags -- so the document would change with the order of the
// calls that produced it. The forms are the ones cobra prints: the command with
// its flags, and the command with its subcommands.
func useLines(c *cobra.Command) []string {
	base := c.CommandPath()
	if rest := strings.TrimSpace(strings.TrimPrefix(c.Use, c.Name())); rest != "" {
		base += " " + rest
	}
	lines := []string{base}
	if !strings.Contains(base, "[flags]") && hasFlags(c) {
		lines[0] = base + " [flags]"
	}
	if len(productCommands(c)) > 0 {
		lines = append(lines, c.CommandPath()+" [command]")
	}
	return lines
}

func hasFlags(c *cobra.Command) bool {
	return len(collect(c.NonInheritedFlags()))+len(collect(c.InheritedFlags())) > 0
}

func quoted(lines []string) []string {
	out := make([]string, len(lines))
	for i, line := range lines {
		out[i] = "`" + line + "`"
	}
	return out
}

func bulletWithSummary(name, summary string) string {
	if summary == "" {
		return "`" + name + "`"
	}
	return "`" + name + "` — " + summary
}

// collect lists the flags of a set in name order, minus the framework's own.
func collect(fs *pflag.FlagSet) []*pflag.Flag {
	var out []*pflag.Flag
	fs.VisitAll(func(f *pflag.Flag) {
		if frameworkFlags[f.Name] {
			return
		}
		out = append(out, f)
	})
	return out
}

// flagItem renders one flag the way a reader needs it: its spelling, its type,
// whether the command refuses to run without it, its default when it has one,
// and the help text verbatim.
func flagItem(f *pflag.Flag) string {
	var b strings.Builder
	b.WriteString("`" + flagSpelling(f) + "`")

	var meta []string
	if required(f) {
		meta = append(meta, "obligatoria")
	}
	if def := defaultOf(f); def != "" {
		meta = append(meta, "predeterminado: "+def)
	}
	if len(meta) > 0 {
		b.WriteString(" (" + strings.Join(meta, ", ") + ")")
	}
	if f.Usage != "" {
		b.WriteString(" — " + f.Usage)
	}
	return b.String()
}

// flagSpelling is the flag as the user types it, with the type in the words the
// help uses: a string slice reads as "strings", never as pflag's own type name.
func flagSpelling(f *pflag.Flag) string {
	name := "--" + f.Name
	if f.Shorthand != "" {
		name = "-" + f.Shorthand + ", " + name
	}
	if ph := placeholder(f); ph != "" {
		name += " " + ph
	}
	return name
}

func placeholder(f *pflag.Flag) string {
	switch typ := f.Value.Type(); typ {
	case "bool":
		return ""
	case "stringSlice":
		return "strings"
	default:
		return typ
	}
}

func required(f *pflag.Flag) bool {
	_, ok := f.Annotations[cobra.BashCompOneRequiredFlag]
	return ok
}

// defaultOf returns the default only when it says something: an empty string, a
// false and a zero are the zero values of their types, not a choice.
func defaultOf(f *pflag.Flag) string {
	switch f.DefValue {
	case "", "false", "0", "[]":
		return ""
	default:
		return f.DefValue
	}
}
