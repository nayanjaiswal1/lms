package canonical

import (
	"fmt"
	"unicode"
)

func isLineBreakRune(r rune) bool { return r == ' ' || r == ' ' }

func checkLine(field, s string) error {
	for _, r := range s {
		if unicode.IsControl(r) || isLineBreakRune(r) {
			return fmt.Errorf("%s: contains a control character (U+%04X)", field, r)
		}
	}
	return nil
}

func checkBody(field, s string) error {
	for _, r := range s {
		if unicode.IsControl(r) && r != '\t' && r != '\n' && r != '\r' {
			return fmt.Errorf("%s: contains a control character (U+%04X)", field, r)
		}
	}
	return nil
}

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
