package output

import "strings"

// Field is one key/value entry of a record block, the layout of the §5.2
// show example: keys aligned on a column, values word-wrapped to what is
// left.
type Field struct {
	Key, Value string
}

// RenderFields renders a key/value block. From 60 columns it keeps the
// aligned column of the example; below that the design goes vertical:
// label above value, one field per line, blank line between fields.
func RenderFields(fields []Field, m Mode) string {
	if len(fields) == 0 {
		return ""
	}
	w := m.cells()
	p := stylesFor(m)
	var lines []string
	if m.Narrow() {
		for i, f := range fields {
			if i > 0 {
				lines = append(lines, "")
			}
			// Label above value; long values wrap under the indent. A
			// keyless field is a plain sentence: value only, as the
			// explanation lines of the example.
			if f.Key != "" {
				lines = append(lines, appendIndent(styled(m, p.key, m.text(f.Key)), m))
			}
			for _, l := range wrapPlain(m.text(f.Value), w-2) {
				lines = append(lines, appendIndent("  "+l, m))
			}
		}
		return strings.Join(lines, "\n")
	}

	// Wide: one column of keys, one of values. An empty key keeps a
	// sentence in the value column, as the example's explanation lines do.
	keyW := 0
	for _, f := range fields {
		if k := stringCellWidth(f.Key); k > keyW {
			keyW = k
		}
	}
	valueX := keyW + 2
	if keyW == 0 {
		valueX = 0
	}
	indentStr := strings.Repeat(" ", m.Indent)
	pad := strings.Repeat(" ", valueX)
	for _, f := range fields {
		key, value := m.text(f.Key), m.text(f.Value)
		first := true
		for _, l := range wrapPlain(value, w-valueX) {
			if first {
				if key != "" {
					lines = append(lines, indentStr+styled(m, p.key, padRight(key, keyW))+"  "+l)
				} else {
					lines = append(lines, indentStr+pad+l)
				}
				first = false
				continue
			}
			lines = append(lines, indentStr+pad+l)
		}
	}
	return strings.Join(lines, "\n")
}

// appendIndent prefixes the mode's indent to one line. Empty lines stay
// empty: an indent on a blank separator would be trailing whitespace.
func appendIndent(line string, m Mode) string {
	if line == "" || m.Indent == 0 {
		return line
	}
	return strings.Repeat(" ", m.Indent) + line
}
