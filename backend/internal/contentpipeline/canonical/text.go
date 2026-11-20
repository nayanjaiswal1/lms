package canonical

import (
	"fmt"
	"unicode"
)

// Bundle content is untrusted and ends up in rendered SQL and lab shell
// scripts. Single-line fields (titles, keys, slugs, paths, ...) may hold no
// control character at all, so a value can never break out of a line-oriented
// context; multi-line bodies may hold tab, LF and CR but no other control
// character (NUL included).

func isLineBreakRune(r rune) bool { return r == ' ' || r == ' ' }

// checkLine returns an error when s holds any control character or Unicode
// line separator.
func checkLine(field, s string) error {
	for _, r := range s {
		if unicode.IsControl(r) || isLineBreakRune(r) {
			return fmt.Errorf("%s: contains a control character (U+%04X)", field, r)
		}
	}
	return nil
}

// checkBody returns an error when s holds a control character other than tab,
// LF or CR.
func checkBody(field, s string) error {
	for _, r := range s {
		if unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r' {
			return fmt.Errorf("%s: contains a control character (U+%04X)", field, r)
		}
	}
	return nil
}

// textCheck accumulates the first violation per field.
type textCheck struct {
	ctx  string
	errs []error
}

func (c *textCheck) line(field, s string) {
	if err := checkLine(c.ctx+": "+field, s); err != nil {
		c.errs = append(c.errs, err)
	}
}

func (c *textCheck) lines(field string, items []string) {
	for i, s := range items {
		c.line(fmt.Sprintf("%s[%d]", field, i), s)
	}
}

func (c *textCheck) body(field, s string) {
	if err := checkBody(c.ctx+": "+field, s); err != nil {
		c.errs = append(c.errs, err)
	}
}
